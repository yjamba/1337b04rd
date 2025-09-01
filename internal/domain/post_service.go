package domain

import (
	"1337B04RD/internal/domain/model"
	"1337B04RD/internal/ports/inbound"
	"1337B04RD/internal/ports/outbound"
	"1337B04RD/pkg/logger"
	"context"
)

type PostService struct {
	repo outbound.PostRepository
}

func NewPostService(repo outbound.PostRepository) inbound.PostService {
	return &PostService{repo: repo}
}

func (h *PostService) Create(ctx context.Context, post model.Post) error {
	if err := h.repo.Create(ctx, post); err != nil {
		logger.Error("Failed to created post", err)
		return err
	}
	return nil 
}

func (h *PostService) Delete(ctx context.Context, id int) error {
	return h.repo.Delete(ctx, id)
}

func (h *PostService) GetByID(ctx context.Context, id int) (model.Post, error) {
	post, err := h.repo.GetByID(ctx, id)
	if err != nil {
		return model.Post{}, err
	}
	return post, nil
}
