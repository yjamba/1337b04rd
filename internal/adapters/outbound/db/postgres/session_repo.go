package postgres

import (
	"1337B04RD/internal/domain/model"
	"context"
	"database/sql"
	"fmt"
	"regexp"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SessionRepository struct {
	pool *pgxpool.Pool
}

func NewSessionRepository(pool *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{pool: pool}
}

func (r *SessionRepository) Create(ctx context.Context, session model.Session) (string, error) {
	// Если ID предоставлен, проверяем его формат
	if session.ID != "" && !isValidUUID(session.ID) {
		return "", fmt.Errorf("invalid UUID format: %s", session.ID)
	}

	query := `
		INSERT INTO sessions (username, avatar_url, role, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`

	var id string
	err := r.pool.QueryRow(ctx, query,
		session.Username, session.AvatarURL,
		session.Role, session.CreatedAt, session.ExpiresAt).Scan(&id)

	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}

	return id, nil
}

func (r *SessionRepository) GetByID(ctx context.Context, id string) (model.Session, error) {
	// Проверяем формат UUID перед запросом
	if id == "" {
		return model.Session{}, fmt.Errorf("session ID cannot be empty")
	}

	if !isValidUUID(id) {
		return model.Session{}, fmt.Errorf("invalid UUID format: %s", id)
	}

	query := `
		SELECT id, username, avatar_url, role, created_at, expires_at
		FROM sessions 
		WHERE id = $1 AND expires_at > NOW()`

	var session model.Session
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&session.ID, &session.Username, &session.AvatarURL,
		&session.Role, &session.CreatedAt, &session.ExpiresAt)

	if err != nil {
		return model.Session{}, fmt.Errorf("failed to get session: %w", err)
	}

	return session, nil
}

// isValidUUID проверяет базовый формат UUID
func isValidUUID(uuid string) bool {
	if len(uuid) != 36 {
		return false
	}

	// Простая проверка формата: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	uuidRegex := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	return uuidRegex.MatchString(uuid)
}

func (r *SessionRepository) UpdateUsername(ctx context.Context, session model.Session) error {
	query := `UPDATE sessions SET username = $2 WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, session.ID, session.Username)
	return err
}

func (r *SessionRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM sessions WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}

func (r *SessionRepository) DeleteExpired(ctx context.Context) error {
	query := `DELETE FROM sessions WHERE expires_at < NOW()`
	_, err := r.pool.Exec(ctx, query)
	return err
}

func (r *SessionRepository) Update(ctx context.Context, session *model.Session) error {
	query := `
		UPDATE sessions 
		SET username = $1, avatar_url = $2, role = $3, expires_at = $4
		WHERE id = $5
	`

	_, err := r.pool.Exec(ctx, query,
		session.Username,
		session.AvatarURL,
		session.Role,
		session.ExpiresAt,
		session.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	return nil
}

func (r *SessionRepository) GetSessionWithAvatar(ctx context.Context, sessionID string, randomAvatarURL string) (*model.Session, error) {
	// 1. Получаем сессию
	var session model.Session
	query := `
		SELECT id, username, avatar_url, role, created_at, expires_at
		FROM sessions
		WHERE id = $1 AND expires_at > NOW()
	`
	err := r.pool.QueryRow(ctx, query, sessionID).Scan(
		&session.ID,
		&session.Username,
		&session.AvatarURL,
		&session.Role,
		&session.CreatedAt,
		&session.ExpiresAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("session not found")
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	// 2. Если аватарка пустая — ставим рандомную
	if session.AvatarURL == "" && randomAvatarURL != "" {
		session.AvatarURL = randomAvatarURL

		updateQuery := `
			UPDATE sessions
			SET avatar_url = $1
			WHERE id = $2
		`
		_, err := r.pool.Exec(ctx, updateQuery, session.AvatarURL, session.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to update avatar: %w", err)
		}
	}

	return &session, nil
}
