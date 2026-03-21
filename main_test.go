package main

import (
	"encoding/json"
	"mediarr-server/internal/database"
	"mediarr-server/internal/metadata"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleHealth)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var response APIResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if !response.Success {
		t.Error("Expected success: true")
	}

	data := response.Data.(map[string]interface{})
	if data["status"] != "ok" {
		t.Errorf("Expected status: ok, got %v", data["status"])
	}
}

func TestSearchHandler_All(t *testing.T) {
	// Need to clear cache or use different query to avoid hits
	query := "inception"
	req, err := http.NewRequest("GET", "/search?query="+query, nil) // type should default to all
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleSearch)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var response APIResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if !response.Success {
		t.Errorf("Expected success: true, got error: %v", response.Error)
	}

	data := response.Data.(map[string]interface{})
	items := data["items"].([]interface{})

	// Since we are using mock-ish providers (unless keys are set), we should at least see items
	// Our TestMain sets up a service with a mock provider for TMDB.
	// But our mock provider only returns 1 movie.
	// We should see that movie.
	if len(items) == 0 {
		t.Error("Expected items in search results")
	}
}

func TestSearchHandler_NoQuery(t *testing.T) {
	req, err := http.NewRequest("GET", "/search", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleSearch)

	handler.ServeHTTP(rr, req)

	var response APIResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response.Success {
		t.Error("Expected success: false when query is missing")
	}

	if response.Error != "query parameter required" {
		t.Errorf("Expected error: query parameter required, got %v", response.Error)
	}
}

func TestMediaListHandler(t *testing.T) {
	// Add some sample data
	db.CreateMediaItem(&database.MediaItem{
		Title:          "Movie 1",
		MediaType:      "movie",
		ExternalSource: "test",
		ExternalID:     "m1",
	})
	db.CreateMediaItem(&database.MediaItem{
		Title:          "Movie 2",
		MediaType:      "movie",
		ExternalSource: "test",
		ExternalID:     "m2",
	})
	db.CreateMediaItem(&database.MediaItem{
		Title:          "Book 1",
		MediaType:      "book",
		ExternalSource: "test",
		ExternalID:     "b1",
	})

	req, err := http.NewRequest("GET", "/media?type=movie", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleMediaList)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var response APIResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if !response.Success {
		t.Fatal("Expected success: true")
	}

	data := response.Data.(map[string]interface{})
	items := data["items"].([]interface{})

	// Check if we have at least 2 movies (might have more from other tests)
	movieCount := 0
	for _, item := range items {
		m := item.(map[string]interface{})
		if m["type"] == "movie" {
			movieCount++
		}
	}
	if movieCount < 2 {
		t.Errorf("Expected at least 2 movies, got %d", movieCount)
	}
}

func TestMediaItemHandler(t *testing.T) {
	id, _ := db.CreateMediaItem(&database.MediaItem{
		Title:          "Specific Item",
		MediaType:      "movie",
		ExternalSource: "test",
		ExternalID:     "specific",
	})

	req, err := http.NewRequest("GET", "/media/"+strconv.FormatInt(id, 10), nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleMediaItem)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var response APIResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if !response.Success {
		t.Fatal("Expected success: true")
	}

	data := response.Data.(map[string]interface{})
	if data["title"] != "Specific Item" {
		t.Errorf("Expected title Specific Item, got %v", data["title"])
	}
}

func TestAuthorsHandler(t *testing.T) {
	db.GetOrCreateAuthor(&database.Author{
		Name: "Test Author",
	})

	req, err := http.NewRequest("GET", "/authors?query=Test", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleAuthors)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var response APIResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if !response.Success {
		t.Fatal("Expected success: true")
	}

	data := response.Data.(map[string]interface{})
	authors := data["authors"].([]interface{})
	if len(authors) == 0 {
		t.Error("Expected at least 1 author, got 0")
	}
}

func TestSettingsHandler_Unauthorized(t *testing.T) {
	db.SetSetting("server.admin_key", "test_admin_key")

	req, err := http.NewRequest("GET", "/settings", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleSettings)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusUnauthorized {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusUnauthorized)
	}
}

func TestSettingsHandler_Authorized(t *testing.T) {
	db.SetSetting("server.admin_key", "test_admin_key")

	req, err := http.NewRequest("GET", "/settings", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-API-Key", "test_admin_key")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleSettings)

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	var response APIResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if !response.Success {
		t.Errorf("Expected success: true, got error: %v", response.Error)
	}
}

func TestMain(m *testing.M) {
	// Setup global variables for testing
	dbPath := "test_main.db"
	var err error
	db, err = database.NewDB(dbPath)
	if err != nil {
		panic(err)
	}

	// We might need to initialize tables
	db.InitSchema()
	db.CreateMusicTables()
	db.Settings() // Ensure settings table is initialized

	db.SetSetting("server.admin_key", "test_admin_key")

	metadataService = metadata.NewService(db, "test_key", "test_mal_id", "test_mal_secret", "http://localhost/callback")

	code := m.Run()

	db.Close()
	os.RemoveAll(dbPath)
	os.RemoveAll(dbPath + ".media_items.idx")
	os.RemoveAll(dbPath + ".api_cache.idx")
	os.RemoveAll(dbPath + ".authors.idx")
	os.RemoveAll(dbPath + ".book_authors.idx")
	os.RemoveAll(dbPath + ".music_artists.idx")
	os.RemoveAll(dbPath + ".music_albums.idx")
	os.RemoveAll(dbPath + ".music_tracks.idx")

	os.Exit(code)
}
