package database

import (
	"database/sql"
	"regexp"
	"strings"
	"time"
)

func NormalizeName(name string) string {
	// Convert to lowercase
	name = strings.ToLower(name)
	// Remove all non-alphanumeric characters (keep spaces)
	reg := regexp.MustCompile(`[^a-z0-9\s]`)
	name = reg.ReplaceAllString(name, "")
	// Replace multiple spaces with single space
	reg = regexp.MustCompile(`\s+`)
	name = strings.TrimSpace(reg.ReplaceAllString(name, " "))
	return name
}

type MediaType string

const (
	MediaTypeMovie MediaType = "movie"
	MediaTypeTV    MediaType = "tv"
	MediaTypeBook  MediaType = "book"
	MediaTypeMusic MediaType = "music"
	MediaTypeManga MediaType = "manga"
)

type MediaItem struct {
	ID             int64     `json:"id"`
	Title          string    `json:"title"`
	MediaType      MediaType `json:"media_type"`
	Year           int       `json:"year,omitempty"`
	Description    string    `json:"description,omitempty"`
	ExternalSource string    `json:"external_source,omitempty"`
	ExternalID     string    `json:"external_id,omitempty"`
	PosterURL      string    `json:"poster_url,omitempty"`
	Rating         float64   `json:"rating,omitempty"`
	Genres         string    `json:"genres,omitempty"`
	Metadata       string    `json:"metadata,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type SearchResult struct {
	Items    []MediaItem `json:"items"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

type Author struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	NameNormalized string    `json:"name_normalized,omitempty"`
	ExternalID     string    `json:"external_id,omitempty"`
	ExternalSrc    string    `json:"external_src,omitempty"`
	Bio            string    `json:"bio,omitempty"`
	AvatarURL      string    `json:"avatar_url,omitempty"`
	WikiURL        string    `json:"wiki_url,omitempty"`
	BirthDate      string    `json:"birth_date,omitempty"`
	DeathDate      string    `json:"death_date,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type DB struct {
	*sql.DB
}

func NewDB(dataSourceName string) (*DB, error) {
	db, err := sql.Open("sqlite3", dataSourceName)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &DB{db}, nil
}

func (db *DB) InitSchema() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS media_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			media_type TEXT NOT NULL,
			year INTEGER,
			description TEXT,
			external_source TEXT,
			external_id TEXT,
			poster_url TEXT,
			rating REAL,
			genres TEXT,
			metadata TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_media_items_type ON media_items(media_type)`,
		`CREATE INDEX IF NOT EXISTS idx_media_items_external ON media_items(external_source, external_id)`,
		`CREATE TABLE IF NOT EXISTS api_cache (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			cache_key TEXT UNIQUE NOT NULL,
			response TEXT,
			expires_at DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_api_cache_key ON api_cache(cache_key)`,
		`CREATE TABLE IF NOT EXISTS authors (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			name_normalized TEXT NOT NULL,
			external_id TEXT,
			external_src TEXT,
			bio TEXT,
			avatar_url TEXT,
			wiki_url TEXT,
			birth_date TEXT,
			death_date TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_authors_name ON authors(name)`,
		`CREATE INDEX IF NOT EXISTS idx_authors_name_norm ON authors(name_normalized)`,
		`CREATE INDEX IF NOT EXISTS idx_authors_external ON authors(external_src, external_id)`,
		`CREATE TABLE IF NOT EXISTS book_authors (book_id INTEGER NOT NULL, author_id INTEGER NOT NULL, role TEXT, PRIMARY KEY (book_id, author_id), FOREIGN KEY (book_id) REFERENCES media_items(id) ON DELETE CASCADE, FOREIGN KEY (author_id) REFERENCES authors(id) ON DELETE CASCADE)`,
		`CREATE INDEX IF NOT EXISTS idx_book_authors_book ON book_authors(book_id)`,
		`CREATE INDEX IF NOT EXISTS idx_book_authors_author ON book_authors(author_id)`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}

	return nil
}

func (db *DB) GetMediaItems(mediaType string, limit, offset int) ([]MediaItem, error) {
	var query string
	var args []interface{}

	if mediaType != "" {
		query = "SELECT id, title, media_type, year, description, external_source, external_id, poster_url, rating, genres, metadata, created_at, updated_at FROM media_items WHERE media_type = ? ORDER BY created_at DESC LIMIT ? OFFSET ?"
		args = []interface{}{mediaType, limit, offset}
	} else {
		query = "SELECT id, title, media_type, year, description, external_source, external_id, poster_url, rating, genres, metadata, created_at, updated_at FROM media_items ORDER BY created_at DESC LIMIT ? OFFSET ?"
		args = []interface{}{limit, offset}
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []MediaItem
	for rows.Next() {
		var item MediaItem
		err := rows.Scan(&item.ID, &item.Title, &item.MediaType, &item.Year, &item.Description, &item.ExternalSource, &item.ExternalID, &item.PosterURL, &item.Rating, &item.Genres, &item.Metadata, &item.CreatedAt, &item.UpdatedAt)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (db *DB) GetMediaItem(id int64) (*MediaItem, error) {
	var item MediaItem
	err := db.QueryRow("SELECT id, title, media_type, year, description, external_source, external_id, poster_url, rating, genres, metadata, created_at, updated_at FROM media_items WHERE id = ?", id).Scan(&item.ID, &item.Title, &item.MediaType, &item.Year, &item.Description, &item.ExternalSource, &item.ExternalID, &item.PosterURL, &item.Rating, &item.Genres, &item.Metadata, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (db *DB) CreateMediaItem(item *MediaItem) (int64, error) {
	result, err := db.Exec("INSERT INTO media_items (title, media_type, year, description, external_source, external_id, poster_url, rating, genres, metadata) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)", item.Title, item.MediaType, item.Year, item.Description, item.ExternalSource, item.ExternalID, item.PosterURL, item.Rating, item.Genres, item.Metadata)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (db *DB) UpdateMediaItem(item *MediaItem) error {
	_, err := db.Exec("UPDATE media_items SET title = ?, media_type = ?, year = ?, description = ?, external_source = ?, external_id = ?, poster_url = ?, rating = ?, genres = ?, metadata = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", item.Title, item.MediaType, item.Year, item.Description, item.ExternalSource, item.ExternalID, item.PosterURL, item.Rating, item.Genres, item.Metadata, item.ID)
	return err
}

func (db *DB) DeleteMediaItem(id int64) error {
	_, err := db.Exec("DELETE FROM media_items WHERE id = ?", id)
	return err
}

func (db *DB) GetCachedResponse(key string) (string, error) {
	var response string
	var expiresAt time.Time
	err := db.QueryRow("SELECT response, expires_at FROM api_cache WHERE cache_key = ? AND expires_at > CURRENT_TIMESTAMP", key).Scan(&response, &expiresAt)
	if err != nil {
		return "", err
	}
	return response, nil
}

func (db *DB) SetCachedResponse(key, response string, duration time.Duration) error {
	_, err := db.Exec("INSERT OR REPLACE INTO api_cache (cache_key, response, expires_at) VALUES (?, ?, datetime('now', '+'||?||' seconds'))", key, response, int(duration.Seconds()))
	return err
}

func (db *DB) GetOrCreateAuthor(author *Author) (int64, error) {
	// Normalize the name
	normalized := NormalizeName(author.Name)
	author.NameNormalized = normalized

	// Check if author exists by normalized name
	var existingID int64
	err := db.QueryRow("SELECT id FROM authors WHERE name_normalized = ? AND external_src = ?", normalized, author.ExternalSrc).Scan(&existingID)
	if err == nil {
		return existingID, nil
	}

	// Create new author
	result, err := db.Exec("INSERT INTO authors (name, name_normalized, external_id, external_src, bio, avatar_url, wiki_url, birth_date, death_date) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)", author.Name, author.NameNormalized, author.ExternalID, author.ExternalSrc, author.Bio, author.AvatarURL, author.WikiURL, author.BirthDate, author.DeathDate)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (db *DB) SearchAuthors(query string, limit int) ([]Author, error) {
	if limit == 0 {
		limit = 20
	}

	// Normalize search query
	normalized := NormalizeName(query)

	rows, err := db.Query("SELECT id, name, name_normalized, external_id, external_src, bio, avatar_url, wiki_url, birth_date, death_date, created_at FROM authors WHERE name_normalized LIKE ? ORDER BY name LIMIT ?", "%"+normalized+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var authors []Author
	for rows.Next() {
		var a Author
		err := rows.Scan(&a.ID, &a.Name, &a.NameNormalized, &a.ExternalID, &a.ExternalSrc, &a.Bio, &a.AvatarURL, &a.WikiURL, &a.BirthDate, &a.DeathDate, &a.CreatedAt)
		if err != nil {
			return nil, err
		}
		authors = append(authors, a)
	}

	return authors, nil
}

func (db *DB) GetAuthorBooks(authorName string, limit, offset int) ([]MediaItem, error) {
	if limit == 0 {
		limit = 20
	}

	// Use normalized name for lookup
	normalized := NormalizeName(authorName)

	rows, err := db.Query(`
		SELECT m.id, m.title, m.media_type, m.year, m.description, m.external_source, m.external_id, m.poster_url, m.rating, m.genres, m.metadata, m.created_at, m.updated_at 
		FROM media_items m
		JOIN book_authors ba ON m.id = ba.book_id
		JOIN authors a ON ba.author_id = a.id
		WHERE m.media_type = 'book' AND a.name_normalized = ?
		ORDER BY m.year DESC
		LIMIT ? OFFSET ?`, normalized, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []MediaItem
	for rows.Next() {
		var item MediaItem
		err := rows.Scan(&item.ID, &item.Title, &item.MediaType, &item.Year, &item.Description, &item.ExternalSource, &item.ExternalID, &item.PosterURL, &item.Rating, &item.Genres, &item.Metadata, &item.CreatedAt, &item.UpdatedAt)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, nil
}

func (db *DB) LinkBookAuthor(bookID, authorID int64) error {
	_, err := db.Exec("INSERT OR IGNORE INTO book_authors (book_id, author_id) VALUES (?, ?)", bookID, authorID)
	return err
}
