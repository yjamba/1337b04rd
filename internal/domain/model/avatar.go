package model

type Avatar struct {
	ID   string `json:"id"`   // ID персонажа в Rick and Morty API
	Name string `json:"name"` // Имя персонажа
	URL  string `json:"url"`  // Ссылка на картинку
}
