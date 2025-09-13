package domain

import (
	"context"
	"fmt"
	"time"

	"1337B04RD/internal/domain/model"
	"1337B04RD/internal/ports/inbound"
	"1337B04RD/internal/ports/outbound"
	"1337B04RD/pkg/logger"
)

type sessionService struct {
	repo    outbound.SessionRepository
	avatars outbound.AvatarProvider
}

func NewSessionService(repo outbound.SessionRepository, avatarProv outbound.AvatarProvider) inbound.SessionService {
	return &sessionService{
		repo:    repo,
		avatars: avatarProv,
	}
}

func (s *sessionService) CreateSession(ctx context.Context) (model.Session, error) {
	// Получаем аватар и имя из API
	name, avatarURL, err := s.avatars.GetRandomAvatar()
	if err != nil {
		// Значения по умолчанию если API недоступно
		name = "Anonymous"
		avatarURL = ""
	}

	// Создаем сессию с пустым ID - БД сама сгенерирует UUID
	session := model.Session{
		ID:        "", // Пустой ID - БД сгенерирует его через DEFAULT gen_random_uuid()
		Username:  name,
		AvatarURL: avatarURL,
		Role:      "user",
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	// Создаем сессию в репозитории
	id, err := s.repo.Create(ctx, session)
	if err != nil {
		return model.Session{}, fmt.Errorf("failed to create session: %w", err)
	}

	// Обновляем ID тем, что вернула БД
	session.ID = id
	return session, nil
}

func (s *sessionService) GetSession(ctx context.Context, id string) (model.Session, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *sessionService) UpdateUsername(ctx context.Context, id string, newUsername string) error {
	logger.Debug("UpdateUsername service called")
	session := model.Session{
		ID:       id,
		Username: newUsername,
	}
	return s.repo.UpdateUsername(ctx, session)
}

func (s *sessionService) DeleteSession(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func (s *sessionService) SetRandomAvatar(ctx context.Context, sessionID string) (*model.Session, error) {
	// Получаем текущую сессию
	session, err := s.repo.GetByID(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}

	// Получаем случайный аватар
	_, avatarURL, err := s.avatars.GetRandomAvatar()
	if err != nil {
		return nil, fmt.Errorf("failed to get random avatar: %w", err)
	}

	// Обновляем аватар в сессии
	session.AvatarURL = avatarURL

	err = s.repo.Update(ctx, &session)
	if err != nil {
		return nil, fmt.Errorf("failed to update session: %w", err)
	}

	return &session, nil // session уже является указателем
}

// SetAvatarByCharacterID устанавливает аватар по ID персонажа Rick & Morty
func (s *sessionService) SetAvatarByCharacterID(ctx context.Context, sessionID string, characterID int) (*model.Session, error) {
	// Получаем текущую сессию
	session, err := s.repo.GetByID(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}

	// Получаем персонажа по ID
	character, err := s.avatars.GetCharacterByID(characterID)
	if err != nil {
		return nil, fmt.Errorf("failed to get character: %w", err)
	}

	// Обновляем аватар в сессии
	session.AvatarURL = character.Image

	err = s.repo.Update(ctx, &session)
	if err != nil {
		return nil, fmt.Errorf("failed to update session: %w", err)
	}

	return &session, nil // session уже является указателем
}

// SetCustomAvatarURL устанавливает кастомный URL аватара
func (s *sessionService) SetCustomAvatarURL(ctx context.Context, sessionID string, avatarURL string) (*model.Session, error) {
	// Получаем текущую сессию
	session, err := s.repo.GetByID(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}

	// Простая валидация URL
	if avatarURL == "" {
		return nil, fmt.Errorf("avatar URL cannot be empty")
	}

	// Обновляем аватар в сессии
	session.AvatarURL = avatarURL

	err = s.repo.Update(ctx, &session)
	if err != nil {
		return nil, fmt.Errorf("failed to update session: %w", err)
	}

	return &session, nil // session уже является указателем
}

// GetSessionWithAvatar возвращает сессию с информацией об аватаре
func (s *sessionService) GetSessionWithAvatar(ctx context.Context, sessionID string) (*model.Session, error) {
	session, err := s.repo.GetByID(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}

	// Если нет аватара или username — сразу рандомим
	needUpdate := false

	if session.AvatarURL == "" {
		if _, avatarURL, err := s.avatars.GetRandomAvatar(); err == nil {
			session.AvatarURL = avatarURL
			needUpdate = true
		}
	}

	if session.Username == "" || session.Username == "Anonymous" {
		if _, name, err := s.avatars.GetRandomAvatar(); err == nil {
			session.Username = name
			needUpdate = true
		}
	}

	if needUpdate {
		if err := s.repo.Update(ctx, &session); err != nil {
			return nil, fmt.Errorf("failed to update session: %w", err)
		}
	}

	return &session, nil
}
