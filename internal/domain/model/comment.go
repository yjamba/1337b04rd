package model

import "time"

type Comment struct {
	ID               string    `json:"id"`
	PostID           string    `json:"post_id"`
	SessionID        string    `json:"session_id"`
	ReplyToCommentID *string   `json:"reply_to_comment_id"` // nullable for nested comments
	Text             string    `json:"text"`                // changed from Content to Text
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	Username         string    `json:"username"`
	AvatarURL        string    `json:"avatar_url"`
}
