package main

import (
	"1337B04RD/config"
	"1337B04RD/internal/adapters/inbound/httptransport"
	"1337B04RD/internal/adapters/inbound/httptransport/handler"
	"1337B04RD/internal/adapters/inbound/httptransport/middleware"
	"1337B04RD/internal/adapters/outbound/db"
	"1337B04RD/internal/adapters/outbound/db/postgres"
	minio "1337B04RD/internal/adapters/outbound/minIO"
	"1337B04RD/internal/adapters/outbound/rickandmorty"
	"1337B04RD/internal/domain"
	"1337B04RD/internal/domain/model"
	"1337B04RD/internal/routes"
	"1337B04RD/pkg/logger"
	"1337B04RD/templates"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
)

func main() {
	cfg := config.Load()
	if cfg.Help {
		fmt.Println("Usage: 1337b04rd [--port <N>]")
		return
	}

	logger.Init()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Подключаем БД
	pool, err := db.NewPostgresPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("Failed to connect to DB: " + err.Error())
		os.Exit(1)
	}
	defer pool.Close()

	// Подключаем MinIO
	storage := minio.NewMinIO(cfg.S3Endpoint, cfg.S3AccessKey, cfg.S3SecretKey)

	// Подключаем Rick & Morty API
	avatarProvider := rickandmorty.NewRickMorty()

	// Репозитории
	postRepo := postgres.NewPostgresPostRepo(pool)
	commentRepo := postgres.NewPostgresCommentRepo(pool)
	sessionRepo := postgres.NewSessionRepository(pool)

	// Сервисы - исправлен тип avatarProvider (убрано разыменование)
	postService := domain.NewPostService(postRepo, storage, sessionRepo, commentRepo, avatarProvider)
	commentService := domain.NewCommentService(commentRepo)
	sessionService := domain.NewSessionService(sessionRepo, avatarProvider)

	// Хендлеры
	postHandler := handler.NewPostHandler(postService, sessionService, avatarProvider)
	commentHandler := handler.NewCommentHandler(commentService)
	sessionHandler := handler.NewSessionHandler(sessionService)
	avatarHandler := handler.NewAvatarHandler(avatarProvider)

	// Роутер с обновленными эндпоинтами
	mux := routes.SetupRoutes(postHandler, commentHandler, sessionHandler, avatarHandler)

	// Загружаем шаблоны
	if err := templates.LoadTemplates("templates/*.html"); err != nil {
		logger.Error("Failed to load templates:" + err.Error())
		os.Exit(1)
	}

	// Создаем middleware для сессий
	sessionMiddleware := middleware.NewSessionMiddleware(sessionService)

	// HTML роуты - добавляем их ДО применения middleware
	mux.Handle("GET /", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		posts, err := postService.ListActivePosts(r.Context())
		if err != nil {
			showErrorPage(w, http.StatusInternalServerError, "Failed to load posts")
			return
		}
		templates.Render(w, "catalog.html", posts)
	}))

	mux.Handle("GET /catalog", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		posts, err := postService.ListActivePosts(r.Context())
		if err != nil {
			showErrorPage(w, http.StatusInternalServerError, "Failed to load posts")
			return
		}
		templates.Render(w, "catalog.html", posts)
	}))

	mux.Handle("GET /archive", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		posts, err := postService.ListAllPosts(r.Context())
		if err != nil {
			showErrorPage(w, http.StatusInternalServerError, "Failed to load archive")
			return
		}
		templates.Render(w, "archive.html", posts)
	}))

	mux.Handle("GET /posts/new", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		templates.Render(w, "create-post.html", nil)
	}))

	// Страница выбора аватара
	mux.Handle("GET /avatar-selector", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		templates.Render(w, "avatar-selector.html", nil)
	}))

	// Обработка формы создания поста
	mux.Handle("POST /submit-post", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Парсим данные формы
		err := r.ParseMultipartForm(10 << 20) // до 10 МБ
		if err != nil {
			showErrorPage(w, http.StatusBadRequest, "Invalid form data")
			return
		}

		subject := r.FormValue("subject")
		comment := r.FormValue("comment")
		file, fileHeader, _ := r.FormFile("file")

		// Получаем сессию из контекста (после применения middleware)
		sessVal := r.Context().Value("session")
		if sessVal == nil {
			showErrorPage(w, http.StatusUnauthorized, "Session not found")
			return
		}
		session := sessVal.(*model.Session)

		// Используем реальный session ID вместо "temp-session-id"
		err = postService.CreateFromForm(r.Context(), session.ID, subject, comment, file, fileHeader)
		if err != nil {
			showErrorPage(w, http.StatusInternalServerError, "Failed to create post: "+err.Error())
			return
		}

		// Перенаправляем на каталог
		http.Redirect(w, r, "/catalog", http.StatusSeeOther)
	}))

	// HTML версии постов
	mux.Handle("GET /post/{id}", http.HandlerFunc(postHandler.ServePostHTML))
	mux.Handle("GET /archive-post/{id}", http.HandlerFunc(postHandler.ServeArchivePostHTML))

	// Статические файлы
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))

	// Оборачиваем весь роутер в middleware сессии
	handlerWithSession := sessionMiddleware.WithSession(mux)

	// Сервер
	srv := httptransport.NewServer(cfg.Port, handlerWithSession)

	logger.Info("Server starting on port " + strconv.Itoa(cfg.Port))
	logger.Info("Available avatar endpoints:")
	logger.Info("  GET /api/avatar/random - Random Rick & Morty avatar")
	logger.Info("  GET /api/avatars?count=5 - Multiple random avatars")
	logger.Info("  GET /api/avatars/search?name=rick - Search avatars by name")
	logger.Info("  GET /api/avatars/alive?page=1 - Get alive characters")

	// Обработка сигналов
	go func() {
		sigch := make(chan os.Signal, 1)
		signal.Notify(sigch, syscall.SIGINT, syscall.SIGTERM)
		<-sigch
		logger.Info("Shutting down server...")
		cancel()
	}()

	if err := srv.Start(); err != nil {
		logger.Error("Server stopped with error: " + err.Error())
	}
}

// Helper для страниц ошибок
func showErrorPage(w http.ResponseWriter, code int, message string) {
	w.WriteHeader(code)
	templates.Render(w, "error.html", map[string]interface{}{
		"Code":    code,
		"Message": message,
	})
}
