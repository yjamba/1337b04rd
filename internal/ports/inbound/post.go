package inbound

import (
	"1337B04RD/internal/domain/model"
	"context"
	"mime/multipart"
)

type PostService interface {
	Create(ctx context.Context, post model.Post, image []byte) error
	CreateFromForm(
		ctx context.Context,
		sessionID, subject, comment string,
		file multipart.File,
		fileHeader *multipart.FileHeader,
	) error
	GetByID(ctx context.Context, id string) (model.Post, error)
	Delete(ctx context.Context, id string) error
	ListPost(ctx context.Context, limit, offset int) ([]model.Post, error)
	ListActivePosts(ctx context.Context) ([]model.Post, error)
	ListAllPosts(ctx context.Context) ([]model.Post, error)
	GetCommentsByPostID(ctx context.Context, postID string) ([]model.Comment, error)
}
