package domain

import (
	"context"
	"fmt"
	"time"

	"1337B04RD/internal/ports/outbound"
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
			s.postRepo.ArchivePost(ctx, 15*time.Minute)
			s.postRepo.DeleteOldPosts(ctx, 10*time.Minute)
		}
	}
}
