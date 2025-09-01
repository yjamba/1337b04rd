package inbound

import (
	"1337B04RD/internal/domain/model"
	"context"
)

// котракты для сервиса
type UserService interface {
	Register(ctx context.Context, u model.User) (int, error)
	GetProfile(ctx context.Context, id int) (model.User, error)
	RemoveAccount(ctx context.Context, id int) error
}
