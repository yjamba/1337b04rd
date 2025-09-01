package outbound

import (
	"1337B04RD/internal/domain/model"
	"context"
)

type PostRepository interface {
	Create(ctx context.Context, post model.Post) error
	GetByID(ctx context.Context, id int) (model.Post, error)
	Delete(ctx context.Context, id int) error
}
