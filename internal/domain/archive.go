package domain

import (
	"1337B04RD/internal/ports/outbound"
	"context"
	"fmt"
	"time"
)

type ArchiverService struct {
	postRepo    outbound.PostRepository
	commentRepo outbound.CommentRepository // Добавляем репозиторий комментариев
	interval    time.Duration
}

// Добавляем commentRepo в конструктор
func NewArchiverService(postRepo outbound.PostRepository, commentRepo outbound.CommentRepository, interval time.Duration) *ArchiverService {
	return &ArchiverService{
		postRepo:    postRepo,
		commentRepo: commentRepo,
		interval:    interval,
	}
}

func (s *ArchiverService) Start(ctx context.Context) {
	go s.run(ctx)
}

func (s *ArchiverService) run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	fmt.Printf("Archiver service started, checking every %v\n", s.interval)

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Archiver service stopped")
			return
		case <-ticker.C:
			s.archiveExpiredPosts(ctx)
		}
	}
}

func (s *ArchiverService) archiveExpiredPosts(ctx context.Context) {
	fmt.Println("=== Checking for expired posts ===")

	posts, err := s.postRepo.ListActivePosts(ctx, 1000, 0)
	if err != nil {
		fmt.Printf("Error getting posts: %v\n", err)
		return
	}

	now := time.Now().UTC()
	archivedCount := 0

	for _, post := range posts {
		// ИСПОЛЬЗУЕМ НОВЫЙ МЕТОД - комментарии от любого пользователя
		lastCommentTime, err := s.commentRepo.LastCommentTime(ctx,"",post.ID)
		if err != nil {
			fmt.Printf("Error getting last comment time for post %s: %v\n", post.ID, err)
			lastCommentTime = post.CreatedAt
		}

		fmt.Printf("Last comment time for post %s: %s\n", post.ID, lastCommentTime.Format("2006-01-02 15:04:05"))

		// Определяем время экспирации
		var expirationTime time.Time
		if lastCommentTime.IsZero() || lastCommentTime.Equal(post.CreatedAt) {
			// Нет комментариев - 10 минут с создания поста
			expirationTime = post.CreatedAt.Add(10 * time.Minute)
			fmt.Printf("No comments found, post expires at: %s\n", expirationTime.Format("15:04:05"))
		} else {
			// Есть комментарии - 15 минут с последнего комментария
			expirationTime = lastCommentTime.Add(15 * time.Minute)
			fmt.Printf("Comments found, post expires at: %s\n", expirationTime.Format("15:04:05"))
		}

		fmt.Printf("Now: %s, Expires at: %s\n", now.Format("15:04:05"), expirationTime.Format("15:04:05"))

		// Проверяем, нужно ли архивировать
		if !post.Archived && expirationTime.Before(now) {
			fmt.Printf("ARCHIVING POST: %s (expired at %s)\n",
				post.ID, expirationTime.Format("2006-01-02 15:04:05"))

			post.Archived = true
			post.UpdatedAt = now

			if err := s.postRepo.Update(ctx, post); err != nil {
				fmt.Printf("Error archiving post %s: %v\n", post.ID, err)
			} else {
				archivedCount++
			}
		} else if post.Archived {
			fmt.Printf("Post %s is already archived\n", post.ID)
		} else {
			fmt.Printf("Post %s is still active (expires at %s)\n", post.ID, expirationTime.Format("15:04:05"))
		}
	}

	if archivedCount > 0 {
		fmt.Printf("Archived %d posts\n", archivedCount)
	} else {
		fmt.Println("No posts to archive")
	}
}
