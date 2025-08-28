package inbound

import (
	"1337B04RD/internal/domain/model"
	"context"
)

type APIPorts interface {
	CreatePost(id, title, content string, ctx context.Context) (model.Post, error)
	GetPost(id string, ctx context.Context) (model.Post, error)
	DeletePost(id string, ctx context.Context) error
}
