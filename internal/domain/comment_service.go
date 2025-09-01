package domain

import "1337B04RD/internal/ports/outbound"

type commentService struct {
	repo outbound.CommentRepository
}
