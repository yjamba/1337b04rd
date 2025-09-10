package handler

import (
	"1337B04RD/internal/adapters/outbound/rickandmorty"
	"1337B04RD/internal/domain/model"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/google/uuid"
)

type AvatarHandler struct {
	rickMortyAPI *rickandmorty.RickMorty
}

func NewAvatarHandler(rickMortyAPI *rickandmorty.RickMorty) *AvatarHandler {
	return &AvatarHandler{
		rickMortyAPI: rickMortyAPI,
	}
}

// GetRandomAvatar возвращает случайный аватар из Rick and Morty
func (a *AvatarHandler) GetRandomAvatar(w http.ResponseWriter, r *http.Request) {
	name, imageURL, err := a.rickMortyAPI.GetRandomAvatar()
	if err != nil {
		http.Error(w, "Failed to get random avatar: "+err.Error(), http.StatusInternalServerError)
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

// GetMultipleAvatars возвращает несколько случайных аватаров для выбора
// Параметр: ?count=5 (по умолчанию 5, максимум 20)
func (a *AvatarHandler) GetMultipleAvatars(w http.ResponseWriter, r *http.Request) {
	countStr := r.URL.Query().Get("count")
	count := 5
	if countStr != "" {
		if c, err := strconv.Atoi(countStr); err == nil && c > 0 && c <= 20 {
			count = c
		}
	}

	avatars := make([]model.Avatar, 0, count)

	for i := 0; i < count; i++ {
		name, imageURL, err := a.rickMortyAPI.GetRandomAvatar()
		if err != nil {
			// Skip this avatar but continue with others
			continue
		}

		avatar := model.Avatar{
			ID:   uuid.New().String(),
			Name: name,
			URL:  imageURL,
		}
		avatars = append(avatars, avatar)
	}

	if len(avatars) == 0 {
		http.Error(w, "Failed to get any avatars", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(avatars)
}

func (h *AvatarHandler) SearchAvatars(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	characters, _ := h.rickMortyAPI.SearchCharacters(name)
	RespondJSON(w, characters)
}

func (h *AvatarHandler) GetAliveAvatars(w http.ResponseWriter, r *http.Request) {
	pageStr := r.URL.Query().Get("page")
	page, _ := strconv.Atoi(pageStr)
	characters, _ := h.rickMortyAPI.GetAliveCharacters(page)
	RespondJSON(w, characters)
}

func RespondJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
