package handler

import (
	"1337B04RD/internal/ports/inbound"
	"net/http"
)

type PostHandler struct {
	service inbound.PostService
}

func NewPostHandler(service inbound.PostService) *PostHandler {
	return &PostHandler{service: service}
}

func (p *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {

}
func (p *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {

}
func (p *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {

}
