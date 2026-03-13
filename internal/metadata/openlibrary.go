package metadata

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"mediarr-server/internal/database"
)

type OpenLibraryProvider struct{}

type OpenLibraryBook struct {
	Key              string   `json:"key"`
	Title            string   `json:"title"`
	AuthorName       []string `json:"author_name"`
	FirstPublishYear int      `json:"first_publish_year"`
	CoverI           int      `json:"cover_i"`
}

type OpenLibrarySearchResponse struct {
	NumFound int               `json:"numFound"`
	Docs     []OpenLibraryBook `json:"docs"`
}

func NewOpenLibraryProvider() *OpenLibraryProvider {
	return &OpenLibraryProvider{}
}

func (p *OpenLibraryProvider) Search(query string) ([]database.MediaItem, error) {
	url := fmt.Sprintf("https://openlibrary.org/search.json?q=%s", url.QueryEscape(query))

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to search books: %w", err)
	}
	defer resp.Body.Close()

	var result OpenLibrarySearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	var items []database.MediaItem
	for _, book := range result.Docs {
		posterURL := ""
		if book.CoverI > 0 {
			posterURL = fmt.Sprintf("https://covers.openlibrary.org/b/id/%d-L.jpg", book.CoverI)
		}

		// Store authors in metadata
		authorsJSON, _ := json.Marshal(book.AuthorName)

		items = append(items, database.MediaItem{
			Title:          book.Title,
			MediaType:      database.MediaTypeBook,
			Year:           book.FirstPublishYear,
			Description:    "",
			ExternalSource: "openlibrary",
			ExternalID:     book.Key,
			PosterURL:      posterURL,
			Genres:         "",
			Metadata:       string(authorsJSON),
		})
	}

	return items, nil
}

func (p *OpenLibraryProvider) GetByID(id string) (*database.MediaItem, error) {
	url := fmt.Sprintf("https://openlibrary.org/works/%s.json", id)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch book details: %w", err)
	}
	defer resp.Body.Close()

	var book struct {
		Title       string      `json:"title"`
		Description interface{} `json:"description"`
		CoverID     int         `json:"cover_id"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&book); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	posterURL := ""
	if book.CoverID > 0 {
		posterURL = fmt.Sprintf("https://covers.openlibrary.org/b/id/%d-L.jpg", book.CoverID)
	}

	var description string
	if desc, ok := book.Description.(string); ok {
		description = desc
	}

	return &database.MediaItem{
		Title:          book.Title,
		MediaType:      database.MediaTypeBook,
		Description:    description,
		ExternalSource: "openlibrary",
		ExternalID:     id,
		PosterURL:      posterURL,
	}, nil
}
