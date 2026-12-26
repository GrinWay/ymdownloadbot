package entity

import (
	"time"
	"ymdownloadbot/asset"

	"github.com/jackc/pgx/v5/pgtype"
)

type Asset struct {
	ID pgtype.UUID `db:"id"`

	UserID pgtype.UUID `db:"user_id"`

	TorrentId string `db:"torrent_id"`

	Status  asset.StatusType `db:"status"`
	AbsPath string           `db:"abs_path"`

	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
