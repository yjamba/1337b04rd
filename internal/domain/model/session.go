package model

import "time"

type Session struct {
	ID        string    `db:"id"`
	Username  string    `db:"username"`
	AvatarURL string    `db:"avatar_url"`
	Role      string    `db:"role"`
	CreatedAt time.Time `db:"created_at"`
	ExpiresAt time.Time `db:"expires_at"`
}
