'use strict';

const express = require('express');
const crypto = require('node:crypto');
const axios = require('axios');
const RutrackerApi = require('rutracker-api');

const app = express();

const PORT = Number(process.env.PORT || 3000);

const SESSION_TTL_MS = Number(
    process.env.SESSION_TTL_MS || 12 * 60 * 60 * 1000
);

const REQUEST_TIMEOUT_MS = 30_000;

const RUTRACKER_BASE_URL = (
    process.env.RUTRACKER_BASE_URL || 'https://rutracker.org'
).replace(/\/+$/, '');

const RUTRACKER_USER_AGENT =
    process.env.RUTRACKER_USER_AGENT ||
    'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36';

const QBITTORRENT_URL = (
    process.env.QBITTORRENT_URL || 'http://qbittorrent:8080'
).replace(/\/+$/, '');

async function addMagnetToQbittorrent(magnetLink) {
  const cookie = await getQbittorrentCookie();

  const headers = {
    Origin: QBITTORRENT_URL,
    Referer: `${QBITTORRENT_URL}/`,
    Cookie: cookie
  };

  const form = new FormData();

  form.append('urls', magnetLink);
  form.append('savepath', '/downloads');
  form.append('contentLayout', 'Subfolder');

  const response = await fetch(
      `${QBITTORRENT_URL}/api/v2/torrents/add`,
      {
        method: 'POST',
        headers,
        body: form,
        signal: AbortSignal.timeout(REQUEST_TIMEOUT_MS)
      }
  );

  const responseBody = await response.text();

  if (!response.ok || responseBody.trim().toLowerCase() === 'fails.') {
    const error = new Error(
        `qBittorrent rejected torrent: HTTP ${response.status}`
    );

    error.statusCode = 502;

    throw error;
  }

  return {
    status: response.status
  };
}

if (!Number.isSafeInteger(PORT) || PORT < 1 || PORT > 65535) {
  throw new Error('Invalid PORT');
}

if (!Number.isSafeInteger(SESSION_TTL_MS) || SESSION_TTL_MS < 60_000) {
  throw new Error('Invalid SESSION_TTL_MS');
}

// Авторизационные сессии.
// token -> { client, expiresAt }
const sessions = new Map();

// RuTracker topic ID -> BitTorrent Info Hash
const torrentHashCache = new Map();

app.disable('x-powered-by');

app.use(express.json({
  limit: '16kb'
}));

/**
 * Создание отдельного экземпляра RuTracker API.
 *
 * Cookie авторизации хранится внутри PageProvider,
 * поэтому экземпляр нельзя разделять между пользователями.
 */
function createRutrackerClient() {
  const client = new RutrackerApi();

  const provider = client.pageProvider;

  // В оригинальной библиотеке используется HTTP.
  // Переключаем все адреса на HTTPS.
  provider.host = RUTRACKER_BASE_URL;

  provider.loginUrl =
      `${RUTRACKER_BASE_URL}/forum/login.php`;

  provider.searchUrl =
      `${RUTRACKER_BASE_URL}/forum/tracker.php`;

  provider.threadUrl =
      `${RUTRACKER_BASE_URL}/forum/viewtopic.php`;

  provider.downloadUrl =
      `${RUTRACKER_BASE_URL}/forum/dl.php`;

  // Используем обновлённый Axios с таймаутом и User-Agent.
  provider.request = axios.create({
    timeout: REQUEST_TIMEOUT_MS,
    headers: {
      'User-Agent': RUTRACKER_USER_AGENT
    }
  });

  return client;
}

/**
 * Обёртка для асинхронных Express-маршрутов.
 */
function asyncHandler(handler) {
  return (req, res, next) => {
    Promise.resolve(handler(req, res, next)).catch(next);
  };
}

function extractInfoHash(magnetLink) {
  const url = new URL(magnetLink);

  if (url.protocol !== 'magnet:') {
    throw new Error('Invalid magnet link');
  }

  const xt = url.searchParams
      .getAll('xt')
      .find(value => /^urn:btih:/i.test(value));

  if (!xt) {
    throw new Error('Magnet link does not contain BitTorrent Info Hash');
  }

  const rawHash = xt.replace(/^urn:btih:/i, '');

  // Обычный hexadecimal Info Hash.
  if (/^[a-f0-9]{40}$/i.test(rawHash)) {
    return rawHash.toLowerCase();
  }

  // Base32 Info Hash.
  if (/^[a-z2-7]{32}$/i.test(rawHash)) {
    return base32ToHex(rawHash);
  }

  throw new Error('Unsupported BitTorrent Info Hash format');
}

async function getQbittorrentCookie() {
  const username = process.env.QBITTORRENT_USERNAME;
  const password = process.env.QBITTORRENT_PASSWORD;

  if (!username || !password) {
    throw new Error('qBittorrent credentials are not configured');
  }

  const loginResponse = await fetch(
      `${QBITTORRENT_URL}/api/v2/auth/login`,
      {
        method: 'POST',

        headers: {
          Origin: QBITTORRENT_URL,
          Referer: `${QBITTORRENT_URL}/`,
          'Content-Type': 'application/x-www-form-urlencoded'
        },

        body: new URLSearchParams({
          username,
          password
        })
      }
  );

  const body = await loginResponse.text();

  const cookies = typeof loginResponse.headers.getSetCookie === 'function'
      ? loginResponse.headers.getSetCookie()
      : [loginResponse.headers.get('set-cookie')].filter(Boolean);

  const cookie = cookies
      .map(value => value.split(';', 1)[0])
      .filter(Boolean)
      .join('; ');

  if (
      !loginResponse.ok ||
      !cookie ||
      body.trim().toLowerCase() === 'fails.'
  ) {
    const error = new Error('qBittorrent authentication failed');
    error.statusCode = 502;

    throw error;
  }

  return cookie;
}

function normalizeTorrentStatus(torrent) {
  const state = torrent.state;

  if (torrent.progress >= 1) {
    return 'completed';
  }

  switch (state) {
    case 'metaDL':
      return 'metadata';

    case 'queuedDL':
      return 'queued';

    case 'downloading':
    case 'forcedDL':
      return 'downloading';

    case 'stalledDL':
      return 'stalled';

    case 'checkingDL':
    case 'checkingResumeData':
      return 'checking';

    case 'allocating':
      return 'allocating';

    case 'pausedDL':
      return 'paused';

    case 'error':
    case 'missingFiles':
      return 'error';

    default:
      return state || 'unknown';
  }
}

async function getQbittorrentTorrentInfo(hash) {
  const cookie = await getQbittorrentCookie();

  const url = new URL(
      '/api/v2/torrents/info',
      QBITTORRENT_URL
  );

  url.searchParams.set('hashes', hash);

  const response = await fetch(url, {
    headers: {
      Cookie: cookie,
      Origin: QBITTORRENT_URL,
      Referer: `${QBITTORRENT_URL}/`
    }
  });

  if (!response.ok) {
    const error = new Error(
        `qBittorrent API returned HTTP ${response.status}`
    );

    error.statusCode = 502;

    throw error;
  }

  const torrents = await response.json();

  if (!Array.isArray(torrents)) {
    throw new Error('Invalid qBittorrent response');
  }

  return torrents.find(
      torrent => torrent.hash.toLowerCase() === hash.toLowerCase()
  ) || null;
}

function base32ToHex(value) {
  const alphabet = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ234567';

  let buffer = 0;
  let bits = 0;
  let result = '';

  for (const char of value.toUpperCase()) {
    const digit = alphabet.indexOf(char);

    if (digit === -1) {
      throw new Error('Invalid Base32 Info Hash');
    }

    buffer = (buffer << 5) | digit;
    bits += 5;

    if (bits >= 8) {
      bits -= 8;

      result += ((buffer >> bits) & 0xff)
          .toString(16)
          .padStart(2, '0');

      buffer &= (1 << bits) - 1;
    }
  }

  if (result.length !== 40) {
    throw new Error('Invalid Base32 Info Hash length');
  }

  return result;
}

/**
 * Проверка Bearer Token.
 */
function requireSession(req, res, next) {
  const authorization = req.get('authorization') || '';

  const match = authorization.match(/^Bearer\s+([a-f0-9]{64})$/i);

  if (!match) {
    return res.status(401).json({
      error: 'Authorization token is required'
    });
  }

  const token = match[1];

  const session = sessions.get(token);

  if (!session) {
    return res.status(401).json({
      error: 'Invalid or expired session'
    });
  }

  if (Date.now() >= session.expiresAt) {
    sessions.delete(token);

    return res.status(401).json({
      error: 'Session expired'
    });
  }

  // Продлеваем время жизни сессии при использовании.
  session.expiresAt = Date.now() + SESSION_TTL_MS;

  req.rutracker = session.client;

  next();
}

/**
 * GET /download/:id/status
 *
 * Получение состояния загрузки торрента.
 */
app.get(
    '/download/:id/status',
    requireSession,
    asyncHandler(async (req, res) => {
      const id = String(req.params.id).trim();

      if (!/^\d+$/.test(id)) {
        return res.status(400).json({
          error: 'Invalid torrent id'
        });
      }

      // Получаем Info Hash из кэша.
      let hash = torrentHashCache.get(id);

      // Если кэша нет, получаем Magnet-ссылку с RuTracker.
      if (!hash) {
        const magnetLink = await req.rutracker.getMagnetLink(id);

        hash = extractInfoHash(magnetLink);

        torrentHashCache.set(id, hash);
      }

      // Запрашиваем состояние у qBittorrent.
      const torrent = await getQbittorrentTorrentInfo(hash);

      if (!torrent) {
        return res.status(404).json({
          id,
          status: 'not_found',
          message: 'Torrent not found in qBittorrent'
        });
      }

      const progress = Number(torrent.progress) || 0;

      return res.status(200).json({
        id,
        hash,

        name: torrent.name,

        status: normalizeTorrentStatus(torrent),
        state: torrent.state,

        progress: Number((progress * 100).toFixed(2)),

        download_speed: torrent.dlspeed,
        upload_speed: torrent.upspeed,

        downloaded: torrent.downloaded,
        completed: torrent.completed,

        total_size: torrent.total_size,
        selected_size: torrent.size,
        amount_left: torrent.amount_left,

        eta: torrent.eta >= 0 ? torrent.eta : null,

        seeds: torrent.num_seeds,
        peers: torrent.num_leechs,

        content_path: torrent.content_path,
        save_path: torrent.save_path
      });
    })
);

/**
 * POST /login
 *
 * Авторизация пользователя на RuTracker.
 */
app.post('/login', asyncHandler(async (req, res) => {
  const { username, password } = req.body || {};

  if (
      typeof username !== 'string' ||
      typeof password !== 'string' ||
      !username.trim() ||
      !password
  ) {
    return res.status(400).json({
      error: 'username and password are required'
    });
  }

  const client = createRutrackerClient();

  await client.login({
    username: username.trim(),
    password
  });

  // Генерируем криптографически стойкий токен.
  const token = crypto.randomBytes(32).toString('hex');

  const expiresAt = Date.now() + SESSION_TTL_MS;

  sessions.set(token, {
    client,
    expiresAt
  });

  return res.status(200).json({
    token,
    token_type: 'Bearer',
    expires_at: new Date(expiresAt).toISOString()
  });
}));

/**
 * POST /search
 *
 * Поиск раздач.
 */
app.post('/search', requireSession, asyncHandler(async (req, res) => {
  const { query, sort, order } = req.body || {};

  const allowedSort = [
    'registered',
    'title',
    'downloads',
    'size',
    'lastMessage',
    'seeds',
    'leeches'
  ];

  if (typeof query !== 'string' || !query.trim()) {
    return res.status(400).json({
      error: 'query is required'
    });
  }

  if (sort !== undefined && !allowedSort.includes(sort)) {
    return res.status(400).json({
      error: 'Invalid sort parameter'
    });
  }

  if (order !== undefined && !['asc', 'desc'].includes(order)) {
    return res.status(400).json({
      error: 'Invalid order parameter'
    });
  }

  if (order !== undefined && sort === undefined) {
    return res.status(400).json({
      error: 'sort is required when order is specified'
    });
  }

  const torrents = await req.rutracker.search({
    query: query.trim(),
    sort,
    order
  });

  return res.status(200).json(torrents);
}));

/**
 * POST /download
 *
 * Получение торрент-файла.
 *
 * Файл передаётся потоком, без загрузки целиком в RAM.
 */
app.post('/download', requireSession, asyncHandler(async (req, res) => {
  const id = String(req.body?.id ?? '').trim();

  if (!/^\d+$/.test(id)) {
    return res.status(400).json({
      error: 'Valid torrent id is required'
    });
  }

  // Получаем Magnet-ссылку с RuTracker.
  const magnetLink = await req.rutracker.getMagnetLink(id);

  if (
      typeof magnetLink !== 'string' ||
      !magnetLink.startsWith('magnet:?')
  ) {
    throw new Error('Invalid magnet link returned by RuTracker');
  }

  // Передаём Magnet-ссылку торрент-клиенту.
  const hash = extractInfoHash(magnetLink);

  const result = await addMagnetToQbittorrent(magnetLink);

  torrentHashCache.set(id, hash);

  return res.status(202).json({
    id,
    hash,
    status: 'queued',
    message: 'Torrent added to download queue',
    download_path: '/downloads',
    qbittorrent_status: result.status
  });
}));

/**
 * Healthcheck Docker Compose.
 */
app.get('/', (req, res) => {
  res.status(200).json({
    service: 'rutracker-api',
    status: 'ok'
  });
});

/**
 * Неизвестный маршрут.
 */
app.use((req, res) => {
  res.status(404).json({
    error: 'Not found'
  });
});

/**
 * Общий обработчик ошибок.
 */
app.use((err, req, res, next) => {
  if (res.headersSent) {
    return next(err);
  }

  let status = Number.isInteger(err.statusCode)
      ? err.statusCode
      : 500;

  if (err.type === 'entity.parse.failed') {
    status = 400;
  } else if (
      err.name === 'AuthorizationError' ||
      err.name === 'NotAuthorizedError'
  ) {
    status = 401;
  } else if (err.name === 'ValidationError') {
    status = 400;
  } else if (err.isAxiosError) {
    status = 502;
  }

  // Не выводим объект Axios целиком:
  // он потенциально содержит данные авторизации.
  console.error(`[rutracker-api] ${err.name || 'Error'}`);

  return res.status(status).json({
    error: status >= 500
        ? 'RuTracker request failed'
        : err.message
  });
});

/**
 * Удаление просроченных сессий.
 */
const cleanupTimer = setInterval(() => {
  const now = Date.now();

  for (const [token, session] of sessions.entries()) {
    if (now >= session.expiresAt) {
      sessions.delete(token);
    }
  }
}, 60_000);

cleanupTimer.unref();

/**
 * Запуск HTTP-сервера.
 */
app.listen(PORT, '0.0.0.0', () => {
  console.log(`RuTracker API listening on port ${PORT}`);
});