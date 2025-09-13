package domain

import (
	"context"
	"errors"
	"fmt"
	"time"

	"1337B04RD/internal/domain/model"
	"1337B04RD/internal/ports/inbound"
	"1337B04RD/internal/ports/outbound"
)

type commentService struct {
	repo outbound.CommentRepository
}

func NewCommentService(repo outbound.CommentRepository) inbound.CommentService {
	return &commentService{repo: repo}
}

func (s *commentService) AddComment(ctx context.Context, comm model.Comment) (string, error) {
	fmt.Printf("commentService.AddComment called: PostID=%s, SessionID=%s, Text=%s, ReplyTo=%v\n",
		comm.PostID, comm.SessionID, comm.Text, comm.ReplyToCommentID)

	// Валидация текста
	if len(comm.Text) == 0 {
		fmt.Println("Validation failed: empty text")
		return "", errors.New("comment text cannot be empty")
	}
	if len(comm.Text) > 1000 {
		fmt.Println("Validation failed: text too long")
		return "", errors.New("comment too long")
	}

	// Проверка существования поста
	exists, err := s.repo.PostExists(ctx, comm.PostID)
	if err != nil {
		fmt.Printf("PostExists error: %v\n", err)
		return "", err
	}
	if !exists {
		fmt.Printf("Post not found: %s\n", comm.PostID)
		return "", errors.New("post not found")
	}
	fmt.Printf("Post exists: %v\n", exists)

	// Ограничение частоты комментирования
	lastCommentTime, err := s.repo.LastCommentTime(ctx, comm.SessionID, comm.PostID)
	if err != nil {
		fmt.Printf("LastCommentTime error: %v\n", err)
		return "", err
	}
	fmt.Printf("Last comment time: %v, Now: %v, Difference: %v\n",
		lastCommentTime, time.Now(), time.Since(lastCommentTime))

	if !lastCommentTime.IsZero() && time.Since(lastCommentTime) < 5*time.Second {
		fmt.Printf("Rate limit exceeded: %v since last comment\n", time.Since(lastCommentTime))
		return "", errors.New("you are commenting too fast, wait a few seconds")
	}

	// Создание комментария
	fmt.Println("Calling repo.Create...")
	id, err := s.repo.Create(ctx, comm)
	if err != nil {
		fmt.Printf("Repo.Create error: %v\n", err)
		return "", err
	}
	err = s.repo.UpdateLastAction(ctx, comm.PostID)
	if err != nil {
		fmt.Println("qweqweewqeqw")
		return "", err
	}

	fmt.Printf("Comment created successfully with ID: %s\n", id)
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
