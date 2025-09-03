package model

import "time"

type Comment struct {
	ID        int       // id
	PostID    int       // ссылка на пост
	UserID    int       // ссылка на пользователя
	Text      string    // текст комментария
	CreatedAt time.Time // когда создан
	UpdatedAt time.Time // когда обновлён
}
