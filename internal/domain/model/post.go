package model

import "time"

type Post struct {
	ID        int
	Title     string
	Content   string
	AuthorID  int
	CreatedAt time.Time
	Archived  bool
}
