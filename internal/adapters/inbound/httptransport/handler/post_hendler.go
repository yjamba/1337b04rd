package handler

import (
	"1337B04RD/internal/adapters/outbound/rickandmorty"
	"1337B04RD/internal/domain/model"
	"1337B04RD/internal/ports/inbound"
	"1337B04RD/templates"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type PostHandler struct {
	service      inbound.PostService
	svcSession   inbound.SessionService
	rickMortyAPI *rickandmorty.RickMorty
}

func NewPostHandler(service inbound.PostService, svcSession inbound.SessionService, rickMortyAPI *rickandmorty.RickMorty) *PostHandler {
	return &PostHandler{
		service:      service,
		svcSession:   svcSession,
		rickMortyAPI: rickMortyAPI,
	}
}

func (p *PostHandler) ServeArchivePostHTML(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id") // или r.PathValue("id") если есть роутер с методом PathValue
	if idStr == "" {
		http.Error(w, "Post ID is required", http.StatusBadRequest)
		return
	}

	// Проверяем UUID
	if _, err := uuid.Parse(idStr); err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	// Получаем пост
	post, err := p.service.GetByID(r.Context(), idStr)
	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	// Проверяем, что пост архивный
	if !post.Archived {
		http.Error(w, "Post is not archived", http.StatusForbidden)
		return
	}

	// Получаем комментарии, если метод есть
	comments, err := p.service.GetCommentsByPostID(r.Context(), post.ID)
	if err != nil {
		comments = []model.Comment{} // если нет комментариев, возвращаем пустой слайс
	}

	// Подготовка структуры для шаблона
	type PostPage struct {
		model.Post
		Comments []model.Comment
	}

	page := PostPage{
		Post:     post,
		Comments: comments,
	}

	// Рендерим шаблон
	err = templates.Render(w, "archive-post.html", page)
	if err != nil {
		http.Error(w, "Failed to render template", http.StatusInternalServerError)
		return
	}
}

func (p *PostHandler) ServePostHTML(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	if _, err := uuid.Parse(idStr); err != nil {
		showErrorPage(w, http.StatusBadRequest, "Invalid post ID")
		return
	}

	post, err := p.service.GetByID(r.Context(), idStr)
	if err != nil {
		showErrorPage(w, http.StatusNotFound, "Post not found")
		return
	}

	// Получаем сессию автора
	authorSession, err := p.svcSession.GetSession(r.Context(), post.SessionID)
	username := "Anonymous"
	avatarURL := "https://rickandmortyapi.com/api/character/avatar/1.jpeg"
	if err == nil {
		username = authorSession.Username
		avatarURL = authorSession.AvatarURL
	}

	// Структура для шаблона
	data := struct {
		PostID    string
		Title     string
		Content   string
		DataTime  string
		UserName  string
		AvatarURL string
		// Comments можно добавить позже, когда будет метод получения
	}{
		PostID:    post.ID,
		Title:     post.Title,
		Content:   post.Content,
		DataTime:  post.CreatedAt.Format("2006-01-02 15:04"),
		UserName:  username,
		AvatarURL: avatarURL,
	}

	templates.Render(w, "post.html", data)
}

// CreatePost with Rick and Morty avatar integration
func (p *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}

	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "missing session cookie", http.StatusUnauthorized)
		return
	}
	sessionID := cookie.Value

	session, err := p.svcSession.GetSession(r.Context(), sessionID)
	if err != nil {
		http.Error(w, "invalid session", http.StatusUnauthorized)
		return
	}

	// Get avatar from Rick and Morty API if not already set in session
	avatarURL := session.AvatarURL
	if avatarURL == "" {
		// Get random Rick and Morty character avatar
		_, imageURL, err := p.rickMortyAPI.GetRandomAvatar()
		if err != nil {
			// Log error but don't fail the request
			// Use a default avatar or leave empty
			avatarURL = ""
		} else {
			avatarURL = imageURL
		}
	}

	// Handle file upload
	var fileData []byte
	file, fileHeader, err := r.FormFile("file")
	if err == nil {
		defer file.Close()
		fileData = make([]byte, fileHeader.Size)
		file.Read(fileData)
	}

	post := model.Post{
		ID:        uuid.New().String(),
		Title:     r.FormValue("subject"),
		Content:   r.FormValue("comment"),
		SessionID: session.Username,
		ImageURL:  avatarURL, // Use Rick and Morty avatar
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = p.service.Create(r.Context(), post, fileData)
	if err != nil {
		http.Error(w, "Failed to create post: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Post created successfully",
		"id":      post.ID,
	})
}

func (p *PostHandler) ListPost(w http.ResponseWriter, r *http.Request) {
	offset := 0
	limit := 10

	posts, err := p.service.ListPost(r.Context(), offset, limit)
	if err != nil {
		http.Error(w, "Failed to list posts: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
}

// GetRandomAvatar endpoint to get Rick and Morty avatars
func (p *PostHandler) GetRandomAvatar(w http.ResponseWriter, r *http.Request) {
	name, imageURL, err := p.rickMortyAPI.GetRandomAvatar()
	if err != nil {
		http.Error(w, "Failed to get avatar: "+err.Error(), http.StatusInternalServerError)
		return
	}

	avatar := model.Avatar{
		ID:   uuid.New().String(),
		Name: name,
		URL:  imageURL,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(avatar)
}

func (p *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	if _, err := uuid.Parse(idStr); err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	post, err := p.service.GetByID(r.Context(), idStr)
	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(post)
}

// DeletePost удаляет пост
func (p *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	if _, err := uuid.Parse(idStr); err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	// Проверяем права доступа через сессию
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	session, err := p.svcSession.GetSession(r.Context(), cookie.Value)
	if err != nil {
		http.Error(w, "Invalid session", http.StatusUnauthorized)
		return
	}

	// Получаем пост для проверки прав
	post, err := p.service.GetByID(r.Context(), idStr)
	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	// Проверяем, что пользователь может удалить пост (автор или админ)
	if post.SessionID != session.Username && session.Role != "admin" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	err = p.service.Delete(r.Context(), idStr)
	if err != nil {
		http.Error(w, "Failed to delete post", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Post deleted successfully"})
}

// GetPostAuthorAvatar возвращает информацию об авторе поста и его аватаре
func (p *PostHandler) GetPostAuthorAvatar(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")
	if postID == "" {
		http.Error(w, "Post ID is required", http.StatusBadRequest)
		return
	}

	post, err := p.service.GetByID(r.Context(), postID)
	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	// Получаем информацию о сессии автора
	session, err := p.svcSession.GetSession(r.Context(), post.SessionID)
	if err != nil {
		// Если сессия не найдена, возвращаем базовую информацию о посте
		authorInfo := map[string]interface{}{
			"post_id":    post.ID,
			"author_id":  post.SessionID,
			"avatar_url": post.ImageURL, // Используем аватар из поста как fallback
			"username":   "Anonymous",
			"post_title": post.Title,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(authorInfo)
		return
	}

	authorInfo := map[string]interface{}{
		"post_id":    post.ID,
		"author_id":  session.ID,
		"username":   session.Username,
		"avatar_url": session.AvatarURL,
		"role":       session.Role,
		"post_title": post.Title,
		"created_at": post.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(authorInfo)
}

func showErrorPage(w http.ResponseWriter, code int, message string) {
	w.WriteHeader(code)
	fmt.Fprintf(w, "<h1>%d - %s</h1>", code, message)
}

func (h *PostHandler) CreatePostFromForm(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Получаем сессию из middleware
	sessVal := ctx.Value("session")
	if sessVal == nil {
		http.Error(w, "No session found", http.StatusUnauthorized)
		return
	}
	session := sessVal.(model.Session)

	// Берём данные из формы
	name := r.FormValue("name")
	subject := r.FormValue("subject")
	comment := r.FormValue("comment")
	file, fileHeader, _ := r.FormFile("file") // file может быть nil

	// Обновляем имя через сервис, если пользователь ввёл своё
	if name != "" && name != session.Username {
		if err := h.svcSession.UpdateUsername(ctx, session.ID, name); err != nil {
			http.Error(w, "Failed to update username", http.StatusInternalServerError)
			return
		}
	}

	// Обновляем аватар через сервис, если передан
	avatarURL := r.FormValue("avatar_url")
	if avatarURL != "" && avatarURL != session.AvatarURL {
		if _, err := h.svcSession.SetCustomAvatarURL(ctx, session.ID, avatarURL); err != nil {
			http.Error(w, "Failed to update avatar", http.StatusInternalServerError)
			return
		}
	}

	// Создаём пост через сервис
	if err := h.service.CreateFromForm(ctx, name, subject, comment, file, fileHeader); err != nil {
		http.Error(w, "Failed to create post", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/catalog", http.StatusSeeOther)
}
