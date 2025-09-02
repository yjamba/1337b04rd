package handler

import "1337B04RD/internal/ports/inbound"

type UserHandler struct {
	service inbound.UserService
}

func NewUserHandler(service inbound.UserService) *UserHandler {
	return &UserHandler{service: service}
}
