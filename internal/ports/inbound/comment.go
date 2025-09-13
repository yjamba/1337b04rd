package inbound

import (
	"context"

	"1337B04RD/internal/domain/model"
)

// контракты для сервиса
type CommentService interface {
	AddComment(ctx context.Context, comm model.Comment) (string, error)
	ListComment(ctx context.Context, postID string) ([]model.Comment, error)
	RemoveComment(ctx context.Context, id string) error
}
