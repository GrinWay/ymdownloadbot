package entity

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// User соответствует таблице "user" из миграции 20261224130029_user.sql.
type User struct {
	ID pgtype.UUID `db:"id"`

	VKUserID int64 `db:"vk_user_id"`

	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`

	LastSeenAt *time.Time `db:"last_seen_at"`
	DisabledAt *time.Time `db:"disabled_at"`
}
