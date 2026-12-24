package entity

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type User struct {
	ID pgtype.UUID `db:"id"`

	VKUserID     *int64  `db:"vk_user_id"`
	VKScreenName *string `db:"vk_screen_name"`
	VKFirstName  *string `db:"vk_first_name"`
	VKLastName   *string `db:"vk_last_name"`
	VKPhotoURL   *string `db:"vk_photo_url"`

	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`

	LastSeenAt *time.Time `db:"last_seen_at"`
	DisabledAt *time.Time `db:"disabled_at"`
}
