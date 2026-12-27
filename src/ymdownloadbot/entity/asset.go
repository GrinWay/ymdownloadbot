package entity

import (
	"time"

	"ymdownloadbot/asset"

	"github.com/jackc/pgx/v5/pgtype"
)

// Asset соответствует колонкам таблицы asset из миграции 20261224130129_asset.sql.
type Asset struct {
	ID     pgtype.UUID `db:"id"`
	UserID pgtype.UUID `db:"user_id"`

	TorrentID        string           `db:"torrent_id"`
	InfoHash         *string          `db:"info_hash"`
	Status           asset.StatusType `db:"status"`
	QBittorrentState *string          `db:"qbittorrent_state"`

	Progress        pgtype.Numeric `db:"progress"`
	DownloadedBytes int64          `db:"downloaded_bytes"`
	TotalBytes      *int64         `db:"total_bytes"`
	DownloadSpeed   int64          `db:"download_speed"`
	ETASeconds      *int64         `db:"eta_seconds"`

	ErrorMessage      *string    `db:"error_message"`
	AbsPath           *string    `db:"abs_path"`
	DownloadStartedAt *time.Time `db:"download_started_at"`
	DownloadedAt      *time.Time `db:"downloaded_at"`

	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
