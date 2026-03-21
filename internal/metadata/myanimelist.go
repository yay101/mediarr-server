package metadata

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"mediarr-server/internal/database"
)

type MyAnimeListProvider struct {
	clientID     string
	clientSecret string
	redirectURL  string
}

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
	Data []JikanManga `json:"data"`
}

type MALManga struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	MainPicture struct {
		Medium string `json:"medium"`
		Large  string `json:"large"`
	} `json:"main_picture"`
	Synopsis string  `json:"synopsis"`
	Mean     float64 `json:"mean"`
	Genres   []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"genres"`
	StartYear int `json:"start_year"`
}

type MALSearchResponse struct {
	Data []struct {
		Node MALManga `json:"node"`
	} `json:"data"`
}

func NewMyAnimeListProvider(clientID, clientSecret, redirectURL string) *MyAnimeListProvider {
	return &MyAnimeListProvider{
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
	}
}

func (p *MyAnimeListProvider) Search(query string) ([]database.MediaItem, error) {
	if p.clientID != "" {
		return p.searchOfficial(query)
	}

	// Fallback to Jikan (no auth)
	searchURL := fmt.Sprintf("https://api.jikan.moe/v4/manga?q=%s&limit=25", url.QueryEscape(query))
	resp, err := http.Get(searchURL)
	if err != nil {
		return nil, fmt.Errorf("failed to search manga via Jikan: %w", err)
	}
	defer resp.Body.Close()

	var result JikanSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode Jikan response: %w", err)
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
			ExternalSource: "mal",
			ExternalID:     strconv.Itoa(manga.MalID),
			PosterURL:      manga.Images.JPG.LargeImageURL,
			Rating:         manga.Score,
			Genres:         genres,
		})
	}
	return items, nil
}

func (p *MyAnimeListProvider) searchOfficial(query string) ([]database.MediaItem, error) {
	searchURL := fmt.Sprintf("https://api.myanimelist.net/v2/manga?q=%s&limit=25&fields=id,title,main_picture,synopsis,mean,genres,start_year", url.QueryEscape(query))

	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-MAL-CLIENT-ID", p.clientID)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to search manga via MAL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("MAL API returned status %d", resp.StatusCode)
	}

	var result MALSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode MAL response: %w", err)
	}

	var items []database.MediaItem
	for _, entry := range result.Data {
		manga := entry.Node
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
			Year:           manga.StartYear,
			Description:    manga.Synopsis,
			ExternalSource: "mal",
			ExternalID:     strconv.Itoa(manga.ID),
			PosterURL:      manga.MainPicture.Large,
			Rating:         manga.Mean,
			Genres:         genres,
		})
	}
	return items, nil
}

func (p *MyAnimeListProvider) GetByID(id string) (*database.MediaItem, error) {
	if p.clientID != "" {
		return p.getOfficial(id)
	}

	searchURL := fmt.Sprintf("https://api.jikan.moe/v4/manga/%s", id)
	resp, err := http.Get(searchURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch manga details via Jikan: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Data JikanManga `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode Jikan response: %w", err)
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
		ExternalSource: "mal",
		ExternalID:     strconv.Itoa(manga.MalID),
		PosterURL:      manga.Images.JPG.LargeImageURL,
		Rating:         manga.Score,
		Genres:         genres,
	}, nil
}

func (p *MyAnimeListProvider) getOfficial(id string) (*database.MediaItem, error) {
	apiURL := fmt.Sprintf("https://api.myanimelist.net/v2/manga/%s?fields=id,title,main_picture,synopsis,mean,genres,start_year", id)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-MAL-CLIENT-ID", p.clientID)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch manga details via MAL: %w", err)
	}
	defer resp.Body.Close()

	var manga MALManga
	if err := json.NewDecoder(resp.Body).Decode(&manga); err != nil {
		return nil, fmt.Errorf("failed to decode MAL response: %w", err)
	}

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
		Year:           manga.StartYear,
		Description:    manga.Synopsis,
		ExternalSource: "mal",
		ExternalID:     strconv.Itoa(manga.ID),
		PosterURL:      manga.MainPicture.Large,
		Rating:         manga.Mean,
		Genres:         genres,
	}, nil
}
