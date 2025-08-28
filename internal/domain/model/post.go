package model

import "time"

type Post struct {
	ID        string //id поста
	UserID    string // айди автора
	Title     string // заголовок
	Content   string // текст поста
	ImageURL  string // опционально картинка поста
	CreatedAt time.Time // дата создания поста
	User      *User // 
}
