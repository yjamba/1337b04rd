package handler

import (
	"1337B04RD/internal/ports/inbound"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type SessionHandler struct {
	service inbound.SessionService
}

func NewSessionHandler(service inbound.SessionService) *SessionHandler {
	return &SessionHandler{service: service}
}

// Создание новой сессии
func (h *SessionHandler) CreateSession(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	session, err := h.service.CreateSession(ctx)
	if err != nil {
		http.Error(w, "failed to create session: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Если роль пустая, ставим по умолчанию
	if session.Role == "" {
		session.Role = "user"
	}

	// Устанавливаем cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    session.ID,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // ставьте true, если используете HTTPS
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(7 * 24 * time.Hour),
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(session)
}

// Получение сессии по ID
func (h *SessionHandler) GetSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if _, err := uuid.Parse(id); err != nil {
		http.Error(w, "invalid UUID format", http.StatusBadRequest)
		return
	}

	session, err := h.service.GetSession(r.Context(), id)
	if err != nil {
		http.Error(w, "session not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(session)
}

// Обновление username
func (h *SessionHandler) UpdateUsername(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if _, err := uuid.Parse(id); err != nil {
		http.Error(w, "invalid UUID format", http.StatusBadRequest)
		return
	}

	var req struct {
		Username string `json:"username"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Username == "" {
		http.Error(w, "username is required", http.StatusBadRequest)
		return
	}

	if err := h.service.UpdateUsername(r.Context(), id, req.Username); err != nil {
		http.Error(w, "failed to update username: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "username updated successfully"})
}

// Удаление сессии
func (h *SessionHandler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if _, err := uuid.Parse(id); err != nil {
		http.Error(w, "invalid UUID format", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteSession(r.Context(), id); err != nil {
		http.Error(w, "failed to delete session: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "session deleted successfully"})
}

func (h *SessionHandler) SetRandomAvatar(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/session/") : len(r.URL.Path)-len("/avatar/random")] // пример, можно через mux vars
	session, err := h.service.SetRandomAvatar(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	RespondJSON(w, session)
}

func (h *SessionHandler) SetCustomAvatar(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/session/") : len(r.URL.Path)-len("/avatar")] // пример
	avatarURL := r.FormValue("avatar_url")
	session, err := h.service.SetCustomAvatarURL(r.Context(), id, avatarURL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	RespondJSON(w, session)
}

func (h *SessionHandler) GetSessionAvatar(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Path[len("/session/") : len(r.URL.Path)-len("/avatar")]
	session, err := h.service.GetSessionWithAvatar(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	RespondJSON(w, session)
}

