package handler

import (
	"1337B04RD/internal/domain/model"
	"1337B04RD/internal/ports/inbound"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type CommentHandler struct {
	service        inbound.CommentService
	sessionService inbound.SessionService
}

func NewCommentHandler(service inbound.CommentService, sessionService inbound.SessionService) *CommentHandler {
	return &CommentHandler{service: service, sessionService: sessionService}
}

func (h *CommentHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	// Устанавливаем CORS заголовки
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// Обрабатываем preflight OPTIONS запрос
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Парсим JSON вместо формы
	var requestData struct {
		PostID  string `json:"post_id"`
		Comment string `json:"comment"`
		ReplyTo string `json:"reply_to,omitempty"`
	}

	// Читаем тело запроса для логирования
	bodyBytes, _ := io.ReadAll(r.Body)
	fmt.Printf("Received comment request body: %s\n", string(bodyBytes))

	// Создаем новый Reader из прочитанных байтов для парсинга
	r.Body = io.NopCloser(bytes.NewReader(bodyBytes))

	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		fmt.Printf("JSON parse error: %v\n", err)
		http.Error(w, `{"error": "failed to parse JSON"}`, http.StatusBadRequest)
		return
	}

	fmt.Printf("Parsed request data: PostID=%s, Comment=%s, ReplyTo=%s\n",
		requestData.PostID, requestData.Comment, requestData.ReplyTo)

	postID := requestData.PostID
	text := requestData.Comment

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

	// Проверяем существование сессии
	_, err = h.sessionService.GetSession(r.Context(), sessionID)
	if err != nil {
		http.Error(w, `{"error": "invalid session"}`, http.StatusUnauthorized)
		return
	}

	// Создаем комментарий
	comment := model.Comment{
		ID:        uuid.New().String(),
		PostID:    postID,
		SessionID: sessionID,
		Text:      text,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Добавляем reply_to если есть (используем правильное имя поля)
	if requestData.ReplyTo != "" {
		comment.ReplyToCommentID = &requestData.ReplyTo // ← Измените здесь
	}

	// Добавляем комментарий
	id, err := h.service.AddComment(r.Context(), comment)
	if err != nil {
		http.Error(w, `{"error": "`+err.Error()+`"}`, http.StatusInternalServerError)
		return
	}

	// Возвращаем успешный ответ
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
