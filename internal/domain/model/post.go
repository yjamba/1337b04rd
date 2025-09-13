package model

import "time"

type Post struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	SessionID   string    `json:"session_id"` // Changed from AuthorID to SessionID
	ImageURL    string    `json:"image_url"`  // Changed from *string to string for consistency with repository
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"` // Added UpdatedAt field that repository expects
	Archived    bool      `json:"archived"`
	ExpiresAt   time.Time `json:"expires_at"`
}
