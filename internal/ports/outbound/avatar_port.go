package outbound

type AvatarProvider interface {
	GetRandomAvatar() (string, string, error)
	GetCharacterByID(id int) (*Character, error)             // Добавить этот метод
	GetMultipleRandomAvatars(count int) ([]Character, error) // Если нужно
	SearchCharacters(name string) ([]Character, error)       // Если нужно
	GetAliveCharacters(page int) ([]Character, error)        // Если нужно
}

type Character struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Status  string `json:"status"`
	Species string `json:"species"`
	Type    string `json:"type"`
	Gender  string `json:"gender"`
	Image   string `json:"image"`
	URL     string `json:"url"`
	Created string `json:"created"`
}
