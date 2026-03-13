package metadata

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"mediarr-server/internal/database"
)

type MyAnimeListProvider struct{}

type JikanManga struct {
	MalID    int    `json:"mal_id"`
	Title    string `json:"title"`
	Synopsis string `json:"synopsis"`
	Images   struct {
		JPG struct {
			ImageURL      string `json:"image_url"`
			SmallImageURL string `json:"small_image_url"`
			LargeImageURL string `json:"large_image_url"`
		} `json:"jpg"`
	} `json:"images"`
	Year   int     `json:"year"`
	Score  float64 `json:"score"`
	Genres []struct {
		Name string `json:"name"`
	} `json:"genres"`
	Type string `json:"type"`
}

type JikanSearchResponse struct {
	Data       []JikanManga `json:"data"`
	Pagination struct {
		TotalItems int `json:"total_items"`
	} `json:"pagination"`
}

func NewMyAnimeListProvider() *MyAnimeListProvider {
	return &MyAnimeListProvider{}
}

func (p *MyAnimeListProvider) Search(query string) ([]database.MediaItem, error) {
	url := fmt.Sprintf("https://api.jikan.moe/v4/manga?q=%s&limit=25", url.QueryEscape(query))

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to search manga: %w", err)
	}
	defer resp.Body.Close()

	var result JikanSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	var items []database.MediaItem
	for _, manga := range result.Data {
		var genres string
		for i, genre := range manga.Genres {
			if i > 0 {
				genres += ", "
			}
			genres += genre.Name
		}

		items = append(items, database.MediaItem{
			Title:          manga.Title,
			MediaType:      database.MediaTypeManga,
			Year:           manga.Year,
			Description:    manga.Synopsis,
			ExternalSource: "jikan",
			ExternalID:     strconv.Itoa(manga.MalID),
			PosterURL:      manga.Images.JPG.LargeImageURL,
			Rating:         manga.Score,
			Genres:         genres,
		})
	}

	return items, nil
}

func (p *MyAnimeListProvider) GetByID(id string) (*database.MediaItem, error) {
	url := fmt.Sprintf("https://api.jikan.moe/v4/manga/%s", id)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch manga details: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Data JikanManga `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	manga := result.Data
	var genres string
	for i, genre := range manga.Genres {
		if i > 0 {
			genres += ", "
		}
		genres += genre.Name
	}

	return &database.MediaItem{
		Title:          manga.Title,
		MediaType:      database.MediaTypeManga,
		Year:           manga.Year,
		Description:    manga.Synopsis,
		ExternalSource: "jikan",
		ExternalID:     strconv.Itoa(manga.MalID),
		PosterURL:      manga.Images.JPG.LargeImageURL,
		Rating:         manga.Score,
		Genres:         genres,
	}, nil
}
