package entity

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type UserLLMToken struct {
	ID     pgtype.UUID `db:"id"`
	UserID pgtype.UUID `db:"user_id"`

	TokenEncrypted []byte `db:"token_encrypted"`

	CreatedAt time.Time `db:"created_at"`

	UpdatedAt *time.Time `db:"updated_at"`

	LastUsedAt *time.Time `db:"last_used_at"`
	ExpiresAt  *time.Time `db:"expires_at"`
	RevokedAt  *time.Time `db:"revoked_at"`
}
