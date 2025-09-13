// middleware/session.go
package middleware

import (
	"context"
	"net/http"
	"time"

	"1337B04RD/internal/domain/model"
)

type SessionService interface {
	GetSessionWithAvatar(ctx context.Context, sessionID string) (*model.Session, error)
	CreateSession(ctx context.Context) (model.Session, error)
}

type SessionMiddleware struct {
	sessionService SessionService
}

func NewSessionMiddleware(service SessionService) *SessionMiddleware {
	return &SessionMiddleware{sessionService: service}
}

func (m *SessionMiddleware) WithSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var session *model.Session
		var err error

		// Проверяем куки сессии
		cookie, err := r.Cookie("session_id")
		if err == nil && cookie.Value != "" {
			// Пытаемся получить существующую сессию
			session, err = m.sessionService.GetSessionWithAvatar(r.Context(), cookie.Value)
			if err != nil {
				// Если сессия не найдена или ошибка, создаем новую
				session = nil
			}
		}

		// Создаем новую сессию если нужно
		if session == nil {
			newSession, err := m.sessionService.CreateSession(r.Context())
			if err != nil {
				http.Error(w, "Failed to create session", http.StatusInternalServerError)
				return
			}
			session = &newSession

			// Устанавливаем куки с UUID, который вернула БД
			http.SetCookie(w, &http.Cookie{
				Name:     "session_id",
				Value:    session.ID, // Здесь уже будет валидный UUID
				Path:     "/",
				HttpOnly: true,
				Secure:   false,
				SameSite: http.SameSiteLaxMode,
				Expires:  time.Now().Add(7 * 24 * time.Hour),
			})
		}

		// Добавляем сессию в контекст
		ctx := context.WithValue(r.Context(), "session", session)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
