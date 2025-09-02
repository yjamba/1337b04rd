package domain

import (
	"1337B04RD/internal/domain/model"
	"1337B04RD/internal/ports/inbound"
	"1337B04RD/internal/ports/outbound"
	"context"
)

type commentService struct {
	repo outbound.CommentRepository
}

func NewCommentService(repo outbound.CommentRepository) inbound.CommentService {
	return &commentService{repo: repo}
}
func (h *commentService) AddComment(ctx context.Context, comm model.Comment) (int, error) {
	return 10, nil
}

func (h *commentService) ListComment(ctx context.Context, postID int) ([]model.Comment, error) {
	return []model.Comment{}, nil
}
func (h *commentService) RemoveComment(ctx context.Context, id int) error {
	return nil
}
