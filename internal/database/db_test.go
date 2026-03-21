package database

import (
	"os"
	"testing"
	"time"
)

func TestDB(t *testing.T) {
	dbPath := "test.db"
	defer os.RemoveAll(dbPath)
	defer os.RemoveAll(dbPath + ".media_items.idx")
	defer os.RemoveAll(dbPath + ".api_cache.idx")

	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("Failed to create DB: %v", err)
	}
	defer db.Close()

	// Test MediaItems
	item := &MediaItem{
		Title:          "Test Movie",
		MediaType:      "movie",
		ExternalSource: "tmdb",
		ExternalID:     "123",
		Year:           2024,
	}

	id, err := db.CreateMediaItem(item)
	if err != nil {
		t.Fatalf("Failed to create media item: %v", err)
	}

	if id == 0 {
		t.Fatal("Expected non-zero ID")
	}

	retrieved, err := db.GetMediaItem(id)
	if err != nil {
		t.Fatalf("Failed to get media item: %v", err)
	}

	if retrieved.Title != item.Title {
		t.Errorf("Expected title %s, got %s", item.Title, retrieved.Title)
	}

	// Test duplicate creation
	id2, err := db.CreateMediaItem(item)
	if err != nil {
		t.Fatalf("Failed to create duplicate media item: %v", err)
	}
	if id != id2 {
		t.Errorf("Expected same ID for duplicate item, got %d and %d", id, id2)
	}

	// Test GetMediaItems
	items, err := db.GetMediaItems("movie", 10, 0)
	if err != nil {
		t.Fatalf("Failed to get media items: %v", err)
	}
	if len(items) != 1 {
		t.Errorf("Expected 1 item, got %d", len(items))
	}

	// Test Cache
	key := "test_key"
	val := "test_val"
	err = db.SetCachedResponse(key, val, time.Minute)
	if err != nil {
		t.Fatalf("Failed to set cache: %v", err)
	}

	cachedVal, err := db.GetCachedResponse(key)
	if err != nil {
		t.Fatalf("Failed to get cache: %v", err)
	}
	if cachedVal != val {
		t.Errorf("Expected cached value %s, got %s", val, cachedVal)
	}

	// Test expired cache
	err = db.SetCachedResponse("expired", "val", -time.Minute)
	if err != nil {
		t.Fatalf("Failed to set expired cache: %v", err)
	}
	_, err = db.GetCachedResponse("expired")
	if err == nil {
		t.Fatal("Expected error for expired cache")
	}
}

func TestNormalizeName(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"The Matrix", "the matrix"},
		{"Inception (2010)", "inception 2010"},
		{"Action & Adventure", "action adventure"},
		{"  Trim  Spaces  ", "trim spaces"},
		{"!!!Special Characters!!!", "special characters"},
	}

	for _, c := range cases {
		result := NormalizeName(c.input)
		if result != c.expected {
			t.Errorf("For input %q, expected %q, got %q", c.input, c.expected, result)
		}
	}
}
