package handler

import (
	"1337B04RD/internal/domain/model"
	"1337B04RD/internal/ports/inbound"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type CommentHandler struct {
	service inbound.CommentService
}

func NewCommentHandler(service inbound.CommentService) *CommentHandler {
	return &CommentHandler{service: service}
}

func (h *CommentHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	// Парсим форму
	err := r.ParseForm()
	if err != nil {
		http.Error(w, `{"error": "failed to parse form"}`, http.StatusBadRequest)
		return
	}

	postID := r.FormValue("post_id")
	text := r.FormValue("comment")

	// Валидация
	if postID == "" {
		http.Error(w, `{"error": "post_id is required"}`, http.StatusBadRequest)
		return
	}
	if text == "" {
		http.Error(w, `{"error": "comment cannot be empty"}`, http.StatusBadRequest)
		return
	}

	// Получаем сессию из куки
	cookie, err := r.Cookie("session_id")
	if err != nil || cookie.Value == "" {
		http.Error(w, `{"error": "missing or invalid session cookie"}`, http.StatusUnauthorized)
		return
	}

	// Проверяем что session_id валидный UUID
	if _, err := uuid.Parse(cookie.Value); err != nil {
		http.Error(w, `{"error": "invalid session format"}`, http.StatusUnauthorized)
		return
	}

	sessionID := cookie.Value

	// Создаем комментарий
	comment := model.Comment{
		ID:        uuid.New().String(),
		PostID:    postID,
		SessionID: sessionID,
		Text:      text,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Добавляем комментарий
	id, err := h.service.AddComment(r.Context(), comment)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	// Возвращаем успешный ответ с полным комментарием
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":         id,
		"post_id":    postID,
		"session_id": sessionID,
		"text":       text,
		"created_at": comment.CreatedAt,
		"updated_at": comment.UpdatedAt,
		"message":    "Comment added successfully",
	})
}

func (h *CommentHandler) ListComments(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")

	// Проверяем что postID валидный UUID
	if _, err := uuid.Parse(postID); err != nil {
		http.Error(w, `{"error": "invalid post ID"}`, http.StatusBadRequest)
		return
	}

	comments, err := h.service.ListComment(r.Context(), postID)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comments)
}

func (h *CommentHandler) RemoveComment(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if _, err := uuid.Parse(id); err != nil {
		http.Error(w, `{"error": "invalid UUID format"}`, http.StatusBadRequest)
		return
	}

	if err := h.service.RemoveComment(r.Context(), id); err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Comment deleted successfully"})
}
