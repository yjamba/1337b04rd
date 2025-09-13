package rickandmorty

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"1337B04RD/internal/ports/outbound"
)

type RickMorty struct {
	client   *http.Client
	baseURL  string
	maxPages int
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

type APIResponse struct {
	Info struct {
		Count int    `json:"count"`
		Pages int    `json:"pages"`
		Next  string `json:"next"`
		Prev  string `json:"prev"`
	} `json:"info"`
	Results []Character `json:"results"`
}

func NewRickMorty() *RickMorty {
	return &RickMorty{
		client:   &http.Client{Timeout: 10 * time.Second}, // обязательно
		baseURL:  "https://rickandmortyapi.com/api",
		maxPages: 0,
	}
}

// Конвертация одного RickMorty.Character в outbound.Character
func toOutboundCharacter(c *Character) *outbound.Character {
	if c == nil {
		return nil
	}
	return &outbound.Character{
		ID:      c.ID,
		Name:    c.Name,
		Status:  c.Status,
		Species: c.Species,
		Type:    c.Type,
		Gender:  c.Gender,
		Image:   c.Image,
		URL:     c.URL,
		Created: c.Created,
	}
}

func (rm *RickMorty) ensureClient() {
	if rm.client == nil {
		rm.client = &http.Client{Timeout: 10 * time.Second}
	}
}

// GetRandomAvatar возвращает случайного персонажа
func (rm *RickMorty) GetRandomAvatar() (string, string, error) {
	rm.ensureClient()

	if rm.maxPages == 0 {
		if err := rm.updateMaxPages(); err != nil {
			return "", "", fmt.Errorf("failed to get character count: %w", err)
		}
	}

	rand.Seed(time.Now().UnixNano())
	id := rand.Intn(826) + 1

	character, err := rm.GetCharacterByID(id)
	if err != nil {
		return "", "", err
	}

	return character.Name, character.Image, nil
}

// GetCharacterByID возвращает outbound.Character
func (rm *RickMorty) GetCharacterByID(id int) (*outbound.Character, error) {
	url := fmt.Sprintf("%s/character/%d", rm.baseURL, id)

	resp, err := rm.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var c Character
	if err := json.NewDecoder(resp.Body).Decode(&c); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return toOutboundCharacter(&c), nil
}

// GetMultipleRandomAvatars возвращает массив outbound.Character
func (rm *RickMorty) GetMultipleRandomAvatars(count int) ([]outbound.Character, error) {
	if count <= 0 || count > 20 {
		return nil, fmt.Errorf("count must be between 1 and 20")
	}

	out := make([]outbound.Character, 0, count)
	usedIDs := make(map[int]bool)
	rand.Seed(time.Now().UnixNano())

	for len(out) < count {
		id := rand.Intn(826) + 1
		if usedIDs[id] {
			continue
		}
		usedIDs[id] = true

		c, err := rm.GetCharacterByID(id)
		if err != nil {
			continue
		}

		out = append(out, *c)
	}

	return out, nil
}

// SearchCharacters возвращает outbound.Character
func (rm *RickMorty) SearchCharacters(name string) ([]outbound.Character, error) {
	if name == "" {
		return []outbound.Character{}, nil
	}

	url := fmt.Sprintf("%s/character/?name=%s", rm.baseURL, name)
	resp, err := rm.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return []outbound.Character{}, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var apiResp APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, err
	}

	out := make([]outbound.Character, len(apiResp.Results))
	for i, c := range apiResp.Results {
		out[i] = *toOutboundCharacter(&c)
	}

	return out, nil
}

// GetAliveCharacters возвращает outbound.Character
func (rm *RickMorty) GetAliveCharacters(page int) ([]outbound.Character, error) {
	url := fmt.Sprintf("%s/character/?status=alive&page=%d", rm.baseURL, page)
	resp, err := rm.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var apiResp APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, err
	}

	out := make([]outbound.Character, len(apiResp.Results))
	for i, c := range apiResp.Results {
		out[i] = *toOutboundCharacter(&c)
	}

	return out, nil
}

// updateMaxPages получает общее количество страниц
func (rm *RickMorty) updateMaxPages() error {
	rm.ensureClient()

	resp, err := rm.client.Get(fmt.Sprintf("%s/character", rm.baseURL))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var apiResp APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return err
	}

	rm.maxPages = apiResp.Info.Pages
	return nil
}
