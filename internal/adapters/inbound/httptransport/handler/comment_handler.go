package handler

import "1337B04RD/internal/ports/inbound"

type CommentHandler struct {
	service inbound.CommentService
}

func NewCommentHandler(service inbound.CommentService) *CommentHandler{
	return &CommentHandler{service: service}
}