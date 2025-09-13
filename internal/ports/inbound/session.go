package inbound

import (
	"context"

	"1337B04RD/internal/domain/model"
)

type SessionService interface {
	CreateSession(ctx context.Context) (model.Session, error)
	GetSession(ctx context.Context, id string) (model.Session, error)
	UpdateUsername(ctx context.Context, id string, newUsername string) error
	DeleteSession(ctx context.Context, id string) error
	SetRandomAvatar(ctx context.Context, sessionID string) (*model.Session, error)
	SetCustomAvatarURL(ctx context.Context, sessionID, avatarURL string) (*model.Session, error)
	GetSessionWithAvatar(ctx context.Context, sessionID string) (*model.Session, error)
}
