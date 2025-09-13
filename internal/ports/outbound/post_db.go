package outbound

import (
	"context"
	"time"

	"1337B04RD/internal/domain/model"
)

type PostRepository interface {
	Create(ctx context.Context, post model.Post) error
	GetByPostID(ctx context.Context, id string) (model.Post, error)
	Delete(ctx context.Context, id string) error
	ListActivePosts(ctx context.Context, limit, offset int) ([]model.Post, error)
	ListAllPosts(ctx context.Context, limit, offset int) ([]model.Post, error) // Added this method
	Update(ctx context.Context, post model.Post) error
	ArchivePost(ctx context.Context, interval time.Duration) error
	DeleteOldPosts(ctx context.Context, interval time.Duration) error
}
