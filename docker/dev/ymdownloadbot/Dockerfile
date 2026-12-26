FROM golang:1.27.1-trixie

WORKDIR /app

# Инструменты разработки
ENV PATH="/usr/local/bin:${PATH}"

# Air — автоматическая перезагрузка приложения
# Delve — Go debugger
# Goose — управление миграциями PostgreSQL
RUN GOBIN=/usr/local/bin go install github.com/air-verse/air@v1.67.4 \
    && GOBIN=/usr/local/bin go install github.com/go-delve/delve/cmd/dlv@v1.28.0 \
    && GOBIN=/usr/local/bin go install github.com/pressly/goose/v3/cmd/goose@v3.26.0 \
    && dlv version \
    && goose -version

# OpenSSL
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        openssl \
        git \
    && git config --system --add safe.directory /app \
    && rm -rf /var/lib/apt/lists/*

# Зависимости Go-проекта
COPY ./src/ymdownloadbot/go.mod ./src/ymdownloadbot/go.sum ./

# Копируем go.mod локальной библиотеки
COPY --from=aicommon . /aicommon/

RUN go mod download

# Аргумент для инвалидации Docker cache сертификатов
# CERT_RENEWAL_ANY_VALUE="$(date +%s%N)" docker compose up -d --build --force-recreate app
ARG CERT_RENEWAL_ANY_VALUE=0

# Генерация SSL-сертификатов
RUN test -n "${CERT_RENEWAL_ANY_VALUE}" \
    && mkdir -p /certs \
    && openssl req -x509 -newkey rsa:2048 -sha256 -days 365 -nodes \
        -keyout /certs/localhost.key \
        -out /certs/localhost.crt \
        -subj "/CN=localhost" \
        -addext "subjectAltName=DNS:localhost,IP:127.0.0.1" \
    && chmod 600 /certs/localhost.key

# По умолчанию Air.
# Docker Compose может переопределить CMD для запуска Delve.
CMD ["air", "-c", "./docker/dev/ymdownloadbot/air.toml"]