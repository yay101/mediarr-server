package metadata

import (
	"mediarr-server/internal/database"
	"testing"
)

type mockProvider struct {
	items []database.MediaItem
	err   error
}

func (m *mockProvider) Search(query string) ([]database.MediaItem, error) {
	return m.items, m.err
}

func (m *mockProvider) GetByID(id string) (*database.MediaItem, error) {
	if m.err != nil {
		return nil, m.err
	}
	if len(m.items) > 0 {
		return &m.items[0], nil
	}
	return nil, nil
}

func TestServiceSearch(t *testing.T) {
	mockItems := []database.MediaItem{
		{Title: "Mock Movie", MediaType: "movie"},
	}

	svc := &Service{
		tmdbProvider: &mockProvider{items: mockItems},
	}

	items, err := svc.Search("movie", "test")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}

	if len(items) != 1 || items[0].Title != "Mock Movie" {
		t.Errorf("Expected 1 mock movie, got %v", items)
	}
}

func TestServiceSearchAll(t *testing.T) {
	mockMovie := database.MediaItem{Title: "Mock Movie", MediaType: "movie"}
	mockBook := database.MediaItem{Title: "Mock Book", MediaType: "book"}

	svc := &Service{
		tmdbProvider:        &mockProvider{items: []database.MediaItem{mockMovie}},
		openLibraryProvider: &mockProvider{items: []database.MediaItem{mockBook}},
		musicBrainzProvider: &mockProvider{},
		myanimelistProvider: &mockProvider{},
	}

	items, err := svc.Search("all", "test")
	if err != nil {
		t.Fatalf("SearchAll failed: %v", err)
	}

	if len(items) < 2 {
		t.Errorf("Expected at least 2 items (movie and book), got %d", len(items))
	}

	foundMovie := false
	foundBook := false
	for _, item := range items {
		if item.Title == "Mock Movie" {
			foundMovie = true
		}
		if item.Title == "Mock Book" {
			foundBook = true
		}
	}

	if !foundMovie || !foundBook {
		t.Errorf("Did not find both expected items: movie=%v, book=%v", foundMovie, foundBook)
	}
}
