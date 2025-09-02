package domain

import (
	"1337B04RD/internal/domain/model"
	"1337B04RD/internal/ports/inbound"
	"1337B04RD/internal/ports/outbound"
	"context"
)

type userService struct {
	repo outbound.UserRepo
}

func NewUserService(repo outbound.UserRepo) inbound.UserService {
	return &userService{repo: repo}
}

func (h *userService) Register(ctx context.Context, u model.User) (int, error) {
	return 10, nil
}
func (h *userService) GetProfile(ctx context.Context, id int) (model.User, error) {
	return model.User{}, nil
}
func (h *userService) RemoveAccount(ctx context.Context, id int) error {
	return nil
}
