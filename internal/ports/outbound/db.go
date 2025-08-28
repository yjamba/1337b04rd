package outbound

import (
	"1337B04RD/internal/domain/model"
	"context"
)

type PostRepository interface {
	Create(ctx context.Context, post model.Post) error
	// GetByID(ctx context.Context, ) error
	// Update(ctx context.Context, ) error
	// Delete(ctx context.Context, ) error
	// List(ctx context.Context, ) error
}
