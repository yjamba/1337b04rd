package domain

import (
	"1337B04RD/internal/adapters/outbound/db/postgres"
	"1337B04RD/internal/domain/model"
	"1337B04RD/pkg/logger"
	"context"
)

type PostService struct {
	repo *postgres.PostgresPostRepository
}

func NewPostService(repo *postgres.PostgresPostRepository) *PostService {
	return &PostService{repo: repo}
}

func (h *PostService) CreatePost(id, title, content string, ctx context.Context) (model.Post, error) {
	post := model.Post{
		ID:      id,
		Title:   title,
		Content: content,
	}
	if err := h.repo.Create(ctx, post); err != nil {
		logger.Error("Елки палки")
	}
	return post, nil
}

func (h *PostService) DeletePost(id string, ctx context.Context) error {
	return nil
}

func (h *PostService) GetPost(id string, ctx context.Context) (model.Post, error) {
	return model.Post{}, nil

}
