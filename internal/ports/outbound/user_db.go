package outbound

import (
	"1337B04RD/internal/domain/model"
	"context"
)

type UserRepo interface {
	Create(ctx context.Context, user model.User, passwordHash string) error
	GetByID(ctx context.Context, id int) (model.User, error)
	Delete(ctx context.Context, id int) error
}
