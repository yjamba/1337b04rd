package outbound

import (
	"context"
	"time"

	"1337B04RD/internal/domain/model"
)

type CommentRepository interface {
	Create(ctx context.Context, c model.Comment) (string, error) // возвращает ID
	GetByID(ctx context.Context, id string) (model.Comment, error)
	GetByPostID(ctx context.Context, postID string) ([]model.Comment, error)
	Delete(ctx context.Context, id string) error

	// Дополнительные методы для бизнес-логики
	PostExists(ctx context.Context, postID string) (bool, error)
	LastCommentTime(ctx context.Context, userID, postID string) (time.Time, error)
	CanUserDelete(ctx context.Context, commentID, userID string) (bool, error)
	UpdateLastAction(ctx context.Context, id string) error
}
