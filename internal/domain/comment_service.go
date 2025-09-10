package domain

import (
	"1337B04RD/internal/domain/model"
	"1337B04RD/internal/ports/inbound"
	"1337B04RD/internal/ports/outbound"
	"context"
	"errors"
	"time"
)

type commentService struct {
	repo outbound.CommentRepository
}

func NewCommentService(repo outbound.CommentRepository) inbound.CommentService {
	return &commentService{repo: repo}
}
func (s *commentService) AddComment(ctx context.Context, comm model.Comment) (string, error) {
	// Валидация текста
	if len(comm.Text) == 0 {
		return "", errors.New("comment text cannot be empty")
	}
	if len(comm.Text) > 1000 {
		return "", errors.New("comment too long")
	}

	// Проверка существования поста
	exists, err := s.repo.PostExists(ctx, comm.PostID)
	if err != nil {
		return "", err
	}
	if !exists {
		return "", errors.New("post not found")
	}

	// Ограничение частоты комментирования
	lastCommentTime, err := s.repo.LastCommentTime(ctx, comm.SessionID, comm.PostID)
	if err != nil {
		return "", err
	}
	if !lastCommentTime.IsZero() && time.Since(lastCommentTime) < 5*time.Second {
		return "", errors.New("you are commenting too fast, wait a few seconds")
	}

	// Создание комментария
	id, err := s.repo.Create(ctx, comm)
	if err != nil {
		return "", err
	}

	return id, nil
}

// Получение списка комментариев для поста
func (s *commentService) ListComment(ctx context.Context, postID string) ([]model.Comment, error) {
	comments, err := s.repo.GetByPostID(ctx, postID)
	if err != nil {
		return nil, err
	}

	return comments, nil
}

// Удаление комментария
func (s *commentService) RemoveComment(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
