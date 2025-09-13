package domain

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"time"

	"1337B04RD/internal/adapters/outbound/rickandmorty"
	"1337B04RD/internal/domain/model"
	"1337B04RD/internal/ports/inbound"
	"1337B04RD/internal/ports/outbound"
	"1337B04RD/pkg/logger"
)

type PostService struct {
	repo        outbound.PostRepository
	storage     outbound.ObjectStorage
	sessions    outbound.SessionRepository
	commentRepo outbound.CommentRepository
	avatars     *rickandmorty.RickMorty
}

func NewPostService(
	repo outbound.PostRepository,
	storage outbound.ObjectStorage,
	sessions outbound.SessionRepository,
	commentRepo outbound.CommentRepository,
	avatars *rickandmorty.RickMorty, // Должен быть указатель
) inbound.PostService {
	return &PostService{
		repo:        repo,
		storage:     storage,
		sessions:    sessions,
		commentRepo: commentRepo,
		avatars:     avatars,
	}
}

func (s *PostService) Create(ctx context.Context, post model.Post, image []byte) error {
	// Валидация
	if post.Title == "" {
		return errors.New("title is required")
	}
	if post.Content == "" {
		return errors.New("content is required")
	}

	if len(image) > 0 {
		bucket := "posts"
		key := post.ID
		reader := bytes.NewReader(image)

		url, err := s.storage.UploadObject(bucket, key, reader)
		if err != nil {
			return err
		}
		post.ImageURL = url
	}

	return s.repo.Create(ctx, post)
}

func (s *PostService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *PostService) GetByID(ctx context.Context, id string) (model.Post, error) {
	post, err := s.repo.GetByPostID(ctx, id)
	if err != nil {
		return model.Post{}, err
	}
	return post, nil
}

func (s *PostService) ListPost(ctx context.Context, limit, offset int) ([]model.Post, error) {
	// Используем репозиторий для получения постов
	posts, err := s.repo.ListActivePosts(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	for _, post := range posts {
		fmt.Println("POST URL FROM DB !!!", post.ImageURL)
		logger.Info("POST URL", post.ImageURL)
	}

	return posts, nil
}

// Реализация PostServiceInterface для HTML страниц
func (s *PostService) ListActivePosts(ctx context.Context) ([]model.Post, error) {
	fmt.Println("=== ListActivePosts CALLED ===")
	posts, err := s.repo.ListActivePosts(ctx, 50, 0) // лимит 50, без offset
	if err != nil {
		return nil, err
	}
	for _, post := range posts {
		fmt.Println("POST URL! ACTIVEPOSTS", post.ImageURL)
	}
	return posts, nil
}

func (s *PostService) ListAllPosts(ctx context.Context) ([]model.Post, error) {
	fmt.Println("=== ListAllePosts CALLED ===")
	posts, err := s.repo.ListAllPosts(ctx, 100, 0) // для архива больше постов
	if err != nil {
		return nil, err
	}

	for _, post := range posts {
		fmt.Println("LIST ALL POSTS", post.ImageURL)
	}
	return posts, nil
}

func (s *PostService) CreateFromForm(
	ctx context.Context,
	sessionID, subject, comment string,
	file multipart.File,
	fileHeader *multipart.FileHeader,
) error {
	logger.Debug("CreateFromForm called")
	var imageURL string
	var err error

	// 1. Если есть файл — сохраняем в MinIO
	if file != nil && fileHeader != nil {
		defer file.Close()
		objectName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), fileHeader.Filename)
		imageURL, err = s.storage.UploadObject("posts", objectName, file)
		if err != nil {
			return fmt.Errorf("failed to upload file: %w", err)
		}
	}

	_, randomAvatarURL, err := s.avatars.GetRandomAvatar()
	if err != nil {
		randomAvatarURL = "" // если не удалось получить — оставляем пустую
	}

	// 2. Получаем текущую сессию с рандомным ником и аватаркой
	session, err := s.sessions.GetSessionWithAvatar(ctx, sessionID, randomAvatarURL)
	if err != nil {
		return fmt.Errorf("failed to get session: %w", err)
	}

	// 3. Создаем пост с данными из сессии
	post := model.Post{
		SessionID: session.ID,
		Title:     subject,
		Content:   comment,
		ImageURL:  imageURL,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, post); err != nil {
		return fmt.Errorf("failed to create post: %w", err)
	}

	return nil
}

func (s *PostService) GetCommentsByPostID(ctx context.Context, postID string) ([]model.Comment, error) {
	// Проверяем, существует ли пост
	post, err := s.repo.GetByPostID(ctx, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to get post: %w", err)
	}
	if post.ID == "" {
		return nil, fmt.Errorf("post not found")
	}

	// Получаем комментарии через репозиторий комментариев
	comments, err := s.commentRepo.GetByPostID(ctx, postID)
	if err != nil {
		return nil, fmt.Errorf("failed to get comments: %w", err)
	}

	return comments, nil
}
