package routes

import (
	"1337B04RD/internal/adapters/inbound/httptransport/handler"
	"net/http"
)

func SetupRoutes(
	postHandler *handler.PostHandler,
	commentHandler *handler.CommentHandler,
	sessionHandler *handler.SessionHandler,
	avatarHandler *handler.AvatarHandler, // Новый handler для аватаров
) *http.ServeMux {

	mux := http.NewServeMux()

	// ------------------- Session API -------------------
	mux.HandleFunc("POST /session", sessionHandler.CreateSession)
	mux.HandleFunc("GET /session/{id}", sessionHandler.GetSession)
	mux.HandleFunc("PATCH /session/{id}", sessionHandler.UpdateUsername)
	mux.HandleFunc("DELETE /session/{id}", sessionHandler.DeleteSession)

	// ------------------- Posts API -------------------
	mux.HandleFunc("POST /posts", postHandler.CreatePost)
	mux.HandleFunc("GET /posts/{id}", postHandler.GetPost)
	mux.HandleFunc("DELETE /posts/{id}", postHandler.DeletePost)
	mux.HandleFunc("GET /posts", postHandler.ListPost)

	// ------------------- Comments API -------------------
	mux.HandleFunc("GET /posts/{id}/comments", commentHandler.ListComments)
	mux.HandleFunc("POST /comments", commentHandler.AddComment)
	mux.HandleFunc("DELETE /comments/{id}", commentHandler.RemoveComment)

	// ------------------- Avatar API (Rick & Morty) -------------------
	mux.HandleFunc("GET /api/avatar/random", avatarHandler.GetRandomAvatar)
	mux.HandleFunc("GET /api/avatars", avatarHandler.GetMultipleAvatars)
	mux.HandleFunc("GET /api/avatars/search", avatarHandler.SearchAvatars)
	mux.HandleFunc("GET /api/avatars/alive", avatarHandler.GetAliveAvatars)

	// ------------------- Session Avatar Management -------------------
	mux.HandleFunc("POST /session/{id}/avatar/random", sessionHandler.SetRandomAvatar)
	mux.HandleFunc("POST /session/{id}/avatar", sessionHandler.SetCustomAvatar)
	mux.HandleFunc("GET /session/{id}/avatar", sessionHandler.GetSessionAvatar)

	// ------------------- Post Avatar Integration -------------------
	mux.HandleFunc("GET /posts/{id}/author-avatar", postHandler.GetPostAuthorAvatar)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))

	return mux
}
