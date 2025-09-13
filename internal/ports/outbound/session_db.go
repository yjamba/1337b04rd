package outbound

import (
	"context"

	"1337B04RD/internal/domain/model"
)

type SessionRepository interface {
	Create(ctx context.Context, session model.Session) (string, error) // возвращает ID
	GetByID(ctx context.Context, id string) (model.Session, error)
	UpdateUsername(ctx context.Context, session model.Session) error
	Delete(ctx context.Context, id string) error
	DeleteExpired(ctx context.Context) error
	Update(ctx context.Context, session *model.Session) error
	GetSessionWithAvatar(ctx context.Context, sessionID string, randomAvatarURL string) (*model.Session, error)
}
