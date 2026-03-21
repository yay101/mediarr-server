package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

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

func generateAPIKey() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

func main() {
	logFile, err := os.OpenFile("/home/dave/workspace/mediarr-server.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		defer logFile.Close()
		log.SetOutput(io.MultiWriter(os.Stdout, logFile))
	}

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

	// Override config with database settings
	if err := cfg.LoadFromDB(db); err != nil {
		log.Printf("Warning: Could not load settings from database: %v", err)
	}

	// Handle Admin API Key
	envAdminKey := os.Getenv("ADMIN_API_KEY")
	if envAdminKey != "" {
		cfg.Server.AdminKey = envAdminKey
		db.SetSetting("server.admin_key", envAdminKey)
	}

	if cfg.Server.AdminKey == "" {
		cfg.Server.AdminKey = generateAPIKey()
		db.SetSetting("server.admin_key", cfg.Server.AdminKey)
		log.Printf("**************************************************")
		log.Printf("GENERATED ADMIN API KEY: %s", cfg.Server.AdminKey)
		log.Printf("Save this key! You will need it for /settings")
		log.Printf("**************************************************")
	}

	metadataService = metadata.NewService(db, cfg.APIKeys.TMDB, cfg.APIKeys.MALClientID, cfg.APIKeys.MALClientSecret, cfg.APIKeys.MALRedirectURL)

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
	http.HandleFunc("/settings", handleSettings)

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
		mediaType = "all"
	}

	if limit == 0 {
		limit = 25
	}
	if page == 0 {
		page = 1
	}

	cacheKey := fmt.Sprintf("search:%s:%s:%d:%d", mediaType, query, page, limit)
	cachedResponse, err := db.GetCachedResponse(cacheKey)
	if err == nil && cachedResponse != "" {
		var cachedItems []database.MediaItem
		if err := json.Unmarshal([]byte(cachedResponse), &cachedItems); err == nil {
			log.Printf("Returning cached results for '%s' (%s)", query, mediaType)
			source := getSourceForType(mediaType)
			standardItems := metadata.ConvertToStandard(cachedItems)
			json.NewEncoder(w).Encode(APIResponse{
				Success: true,
				Data: metadata.SearchResponse{
					Items:    standardItems,
					Total:    len(cachedItems),
					Page:     page,
					PageSize: limit,
					Source:   source + " (cached)",
				},
				Meta: &ResponseMeta{
					Total:    len(cachedItems),
					Page:     page,
					PageSize: limit,
					Source:   source + " (cached)",
				},
			})
			return
		}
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

	// Cache the raw items
	itemsJSON, _ := json.Marshal(items)
	db.SetCachedResponse(cacheKey, string(itemsJSON), 24*time.Hour)

	// Save search results to database (long-term storage)
	savedCount := 0
	for _, item := range items {
		// Only set mediaType if it was requested specifically, otherwise use what provider set
		if mediaType != "all" {
			item.MediaType = database.MediaType(mediaType)
		}
		// Check if exists first to avoid duplicates (simplified)
		_, err := db.CreateMediaItem(&item)
		if err == nil {
			savedCount++
		}
	}
	log.Printf("Search for '%s' (%s): found %d, saved %d items to database", query, mediaType, len(items), savedCount)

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

	if limit <= 0 {
		limit = 20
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

	if limit <= 0 {
		limit = 20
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

func handleSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Check API Key
	apiKey := r.Header.Get("X-API-Key")
	// Also check query param for convenience
	if apiKey == "" {
		apiKey = r.URL.Query().Get("api_key")
	}

	// Get current admin key from DB
	dbAdminKey, err := db.GetSetting("server.admin_key")
	if err != nil {
		// Fallback to environment or generate if not in DB?
		// For security, if it's not in DB and not in ENV, we should probably fail.
		// But during bootstrap we ensure it's in DB.
		log.Printf("Error getting admin key from DB: %v", err)
	}

	if apiKey == "" || apiKey != dbAdminKey {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(APIResponse{Success: false, Error: "Unauthorized: Invalid or missing API Key"})
		return
	}

	if r.Method == "GET" {
		table, err := db.Settings()
		if err != nil {
			json.NewEncoder(w).Encode(APIResponse{Success: false, Error: err.Error()})
			return
		}

		var settings []database.Setting
		table.Scan(func(s database.Setting) bool {
			settings = append(settings, s)
			return true
		})

		json.NewEncoder(w).Encode(APIResponse{
			Success: true,
			Data:    settings,
		})
		return
	}

	if r.Method == "POST" {
		var req struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			json.NewEncoder(w).Encode(APIResponse{Success: false, Error: "invalid request body"})
			return
		}

		if err := db.SetSetting(req.Key, req.Value); err != nil {
			json.NewEncoder(w).Encode(APIResponse{Success: false, Error: err.Error()})
			return
		}

		json.NewEncoder(w).Encode(APIResponse{
			Success: true,
			Data:    map[string]string{"status": "updated"},
		})
		return
	}

	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}
