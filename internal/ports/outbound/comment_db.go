package outbound

import (
	"1337B04RD/internal/domain/model"
	"context"
)

type CommentRepository interface {
	Create(ctx context.Context, c model.Comment) error
	GetByID(ctx context.Context, id int) (model.Comment, error)
	Delete(ctx context.Context, id int) error
}
