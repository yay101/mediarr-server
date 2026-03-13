package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	_ "github.com/mattn/go-sqlite3"
	"mediarr-server/config"
	"mediarr-server/internal/database"
	"mediarr-server/internal/metadata"
)

var db *database.DB
var metadataService *metadata.Service

type APIResponse struct {
	Success bool          `json:"success"`
	Data    interface{}   `json:"data,omitempty"`
	Error   string        `json:"error,omitempty"`
	Meta    *ResponseMeta `json:"meta,omitempty"`
}

type ResponseMeta struct {
	Total    int    `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	Source   string `json:"source,omitempty"`
}
//
func checkRequiredConfig() {
	tmdbKey := os.Getenv("TMDB_API_KEY")
	mbClientID := os.Getenv("MUSICBRAINZ_CLIENT_ID")
	mbClientSecret := os.Getenv("MUSICBRAINZ_CLIENT_SECRET")

	missing := []string{}
	if tmdbKey == "" {
		missing = append(missing, "TMDB_API_KEY")
	}
	if mbClientID == "" {
		missing = append(missing, "MUSICBRAINZ_CLIENT_ID")
	}
	if mbClientSecret == "" {
		missing = append(missing, "MUSICBRAINZ_CLIENT_SECRET")
	}

	if len(missing) > 0 {
		fmt.Println("WARNING: The following environment variables are not set:")
		for _, m := range missing {
			fmt.Printf("  - %s\n", m)
		}
		fmt.Println("Set these environment variables to enable full functionality.")
		fmt.Println("See config/config.yaml for all available options.")
		fmt.Println("")
	}
}

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Printf("Warning: Could not load config file: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" && cfg != nil {
		port = cfg.Server.Port
	}
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" && cfg != nil {
		dbPath = cfg.Database.Path
	}
	if dbPath == "" {
		dbPath = "./mediarr.db"
	}

	checkRequiredConfig()

	var dbErr error
	db, dbErr = database.NewDB(dbPath)
	if dbErr != nil {
		log.Fatalf("Failed to connect to database: %v", dbErr)
	}
	defer db.Close()

	if err := db.InitSchema(); err != nil {
		log.Fatalf("Failed to initialize schema: %v", err)
	}

	if err := db.CreateMusicTables(); err != nil {
		log.Fatalf("Failed to initialize music tables: %v", err)
	}

	metadataService = metadata.NewService(db)

	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/search", handleSearch)
	http.HandleFunc("/media", handleMediaList)
	http.HandleFunc("/media/", handleMediaItem)
	http.HandleFunc("/import/openlibrary", handleOpenLibraryImport)
	http.HandleFunc("/metadata/standardize", handleStandardize)
	http.HandleFunc("/authors", handleAuthors)
	http.HandleFunc("/authors/", handleAuthorBooks)
	// Music endpoints
	http.HandleFunc("/music/artists", handleMusicArtists)
	http.HandleFunc("/music/artists/", handleArtistAlbums)
	http.HandleFunc("/music/albums/", handleAlbumTracks)

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data: map[string]string{
			"status":  "ok",
			"service": "mediarr-server",
		},
	})
}

func handleSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	query := r.URL.Query().Get("query")
	mediaType := r.URL.Query().Get("type")
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if query == "" {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "query parameter required",
		})
		return
	}

	if mediaType == "" {
		mediaType = "movie"
	}

	if limit == 0 {
		limit = 25
	}
	if page == 0 {
		page = 1
	}

	items, err := metadataService.Search(mediaType, query)
	if err != nil {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	// For music, also search for releases (albums) from MusicBrainz
	if mediaType == "music" {
		releaseItems, releaseErr := metadataService.SearchMusicReleases(query)
		if releaseErr == nil && len(releaseItems) > 0 {
			items = append(items, releaseItems...)
		}
	}

	// Save search results to database
	savedCount := 0
	authorCount := 0
	for _, item := range items {
		item.MediaType = database.MediaType(mediaType)
		bookID, err := db.CreateMediaItem(&item)
		if err == nil {
			savedCount++

			// For books, also save authors and link them
			if mediaType == "book" && item.Metadata != "" {
				var authors []string
				if err := json.Unmarshal([]byte(item.Metadata), &authors); err == nil {
					for _, authorName := range authors {
						if authorName != "" {
							author := &database.Author{
								Name:        authorName,
								ExternalSrc: "openlibrary",
							}
							authorID, err := db.GetOrCreateAuthor(author)
							if err == nil {
								authorCount++
								db.LinkBookAuthor(bookID, authorID)
							}
						}
					}
				}
			}
		}
	}
	log.Printf("Search for '%s' (%s): found %d, saved %d items and %d authors to database", query, mediaType, len(items), savedCount, authorCount)

	source := getSourceForType(mediaType)
	standardItems := metadata.ConvertToStandard(items)

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data: metadata.SearchResponse{
			Items:    standardItems,
			Total:    len(items),
			Page:     page,
			PageSize: limit,
			Source:   source,
		},
		Meta: &ResponseMeta{
			Total:    len(items),
			Page:     page,
			PageSize: limit,
			Source:   source,
		},
	})
}

func handleMediaList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	mediaType := r.URL.Query().Get("type")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	if limit == 0 {
		limit = 20
	}

	items, err := db.GetMediaItems(mediaType, limit, offset)
	if err != nil {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	standardItems := metadata.ConvertToStandard(items)

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"items": standardItems,
			"total": len(items),
		},
		Meta: &ResponseMeta{
			Total:    len(items),
			PageSize: limit,
		},
	})
}

func handleMediaItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := r.URL.Path[len("/media/"):]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "invalid id",
		})
		return
	}

	item, err := db.GetMediaItem(id)
	if err != nil {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "not found",
		})
		return
	}

	standardItem := metadata.ConvertItemToStandard(*item)

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    standardItem,
	})
}

func handleOpenLibraryImport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != "POST" {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "POST method required",
		})
		return
	}

	var req struct {
		URL        string `json:"url"`
		MaxRecords int64  `json:"max_records,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "invalid request body",
		})
		return
	}

	if req.URL == "" {
		req.URL = "https://openlibrary.org/data/ol_dump_works_latest.txt.gz"
	}

	maxRecords := req.MaxRecords
	if maxRecords == 0 {
		maxRecords = 10000
	}

	importer := metadata.NewOpenLibraryImporter(db, maxRecords)

	go func() {
		if err := importer.ImportFromURL(req.URL); err != nil {
			log.Printf("Import error: %v", err)
		}
	}()

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"message":     "Import started",
			"max_records": maxRecords,
			"url":         req.URL,
		},
	})
}

func handleStandardize(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req struct {
		Items []database.MediaItem `json:"items"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "invalid request body",
		})
		return
	}

	standardItems := metadata.ConvertToStandard(req.Items)

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data:    standardItems,
	})
}

func getSourceForType(mediaType string) string {
	switch mediaType {
	case "movie", "tv":
		return "tmdb"
	case "book":
		return "openlibrary"
	case "music":
		return "musicbrainz"
	case "manga":
		return "myanimelist"
	default:
		return "unknown"
	}
}

func handleAuthors(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	query := r.URL.Query().Get("query")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if query == "" {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "query parameter required",
		})
		return
	}

	authors, err := db.SearchAuthors(query, limit)
	if err != nil {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"authors": authors,
			"total":   len(authors),
		},
	})
}

func handleAuthorBooks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	authorName := r.URL.Path[len("/authors/"):]
	if authorName == "" {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "author name required",
		})
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	items, err := db.GetAuthorBooks(authorName, limit, offset)
	if err != nil {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	standardItems := metadata.ConvertToStandard(items)

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"author": authorName,
			"items":  standardItems,
			"total":  len(items),
		},
	})
}

func handleMusicArtists(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	query := r.URL.Query().Get("query")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	if query == "" {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "query parameter required",
		})
		return
	}

	artists, err := db.SearchMusicArtists(query, limit)
	if err != nil {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"artists": artists,
			"total":   len(artists),
		},
	})
}

func handleArtistAlbums(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	artistName := r.URL.Path[len("/music/artists/"):]
	if artistName == "" {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "artist name required",
		})
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	albums, err := db.GetArtistAlbums(artistName, limit, offset)
	if err != nil {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"artist": artistName,
			"albums": albums,
			"total":  len(albums),
		},
	})
}

func handleAlbumTracks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	albumIDStr := r.URL.Path[len("/music/albums/"):]
	albumID, err := strconv.ParseInt(albumIDStr, 10, 64)
	if err != nil {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   "invalid album ID",
		})
		return
	}

	tracks, err := db.GetAlbumTracks(albumID)
	if err != nil {
		json.NewEncoder(w).Encode(APIResponse{
			Success: false,
			Error:   err.Error(),
		})
		return
	}

	json.NewEncoder(w).Encode(APIResponse{
		Success: true,
		Data: map[string]interface{}{
			"album_id": albumID,
			"tracks":   tracks,
			"total":    len(tracks),
		},
	})
}
