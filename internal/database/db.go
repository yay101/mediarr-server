package database

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/yay101/embeddb"
)

type DB struct {
	path string
	mu   sync.RWMutex

	core *embeddb.DB

	mediaItems   *embeddb.Table[MediaItem]
	apiCache     *embeddb.Table[APICache]
	settings     *embeddb.Table[Setting]
	authors      *embeddb.Table[Author]
	bookAuthors  *embeddb.Table[BookAuthor]
	musicArtists *embeddb.Table[MusicArtist]
	musicAlbums  *embeddb.Table[MusicAlbum]
	musicTracks  *embeddb.Table[MusicTrack]
}

func NewDB(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	return &DB{path: path}, nil
}

func (db *DB) getCore() (*embeddb.DB, error) {
	db.mu.RLock()
	core := db.core
	db.mu.RUnlock()
	if core != nil {
		return core, nil
	}

	db.mu.Lock()
	defer db.mu.Unlock()

	if db.core != nil {
		return db.core, nil
	}

	opened, err := embeddb.Open(db.path, embeddb.OpenOptions{AutoIndex: true})
	if err != nil {
		return nil, err
	}
	db.core = opened
	return opened, nil
}

func (db *DB) Close() error {
	db.mu.Lock()
	core := db.core
	db.core = nil
	db.mediaItems = nil
	db.apiCache = nil
	db.settings = nil
	db.authors = nil
	db.bookAuthors = nil
	db.musicArtists = nil
	db.musicAlbums = nil
	db.musicTracks = nil
	db.mu.Unlock()

	if core == nil {
		return nil
	}
	return core.Close()
}

func (db *DB) InitSchema() error {
	// embeddb creates tables on first use
	return nil
}

func (db *DB) MediaItems() (*embeddb.Table[MediaItem], error) {
	db.mu.RLock()
	table := db.mediaItems
	db.mu.RUnlock()
	if table != nil {
		return table, nil
	}

	core, err := db.getCore()
	if err != nil {
		return nil, err
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if db.mediaItems != nil {
		return db.mediaItems, nil
	}

	table, err = embeddb.Use[MediaItem](core, "media_items")
	if err != nil {
		return nil, err
	}
	db.mediaItems = table
	return table, nil
}

func (db *DB) APICache() (*embeddb.Table[APICache], error) {
	db.mu.RLock()
	table := db.apiCache
	db.mu.RUnlock()
	if table != nil {
		return table, nil
	}

	core, err := db.getCore()
	if err != nil {
		return nil, err
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if db.apiCache != nil {
		return db.apiCache, nil
	}

	table, err = embeddb.Use[APICache](core, "api_cache")
	if err != nil {
		return nil, err
	}
	db.apiCache = table
	return table, nil
}

func (db *DB) Settings() (*embeddb.Table[Setting], error) {
	db.mu.RLock()
	table := db.settings
	db.mu.RUnlock()
	if table != nil {
		return table, nil
	}

	core, err := db.getCore()
	if err != nil {
		return nil, err
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if db.settings != nil {
		return db.settings, nil
	}

	table, err = embeddb.Use[Setting](core, "settings")
	if err != nil {
		return nil, err
	}
	db.settings = table
	return table, nil
}

func (db *DB) GetSetting(key string) (string, error) {
	table, err := db.Settings()
	if err != nil {
		return "", err
	}

	results, err := table.Query("Key", key)
	if err != nil || len(results) == 0 {
		return "", fmt.Errorf("setting %s not found", key)
	}

	return results[0].Value, nil
}

func (db *DB) SetSetting(key, value string) error {
	table, err := db.Settings()
	if err != nil {
		return err
	}

	existing, _ := table.Query("Key", key)
	if len(existing) > 0 {
		setting := existing[0]
		setting.Value = value
		setting.UpdatedAt = time.Now()
		return table.Update(setting.ID, &setting)
	}

	_, err = table.Insert(&Setting{
		Key:       key,
		Value:     value,
		UpdatedAt: time.Now(),
	})
	return err
}

// Wrapper methods to maintain backward compatibility with main.go and other packages

func (db *DB) GetMediaItems(mediaType string, limit, offset int) ([]MediaItem, error) {
	table, err := db.MediaItems()
	if err != nil {
		return nil, err
	}

	var results []MediaItem
	count := 0
	skip := offset

	table.Scan(func(item MediaItem) bool {
		if mediaType != "" && string(item.MediaType) != mediaType {
			return true
		}

		if skip > 0 {
			skip--
			return true
		}

		results = append(results, item)
		count++

		return count < limit
	})

	return results, nil
}

func (db *DB) GetMediaItem(id int64) (*MediaItem, error) {
	table, err := db.MediaItems()
	if err != nil {
		return nil, err
	}
	item, err := table.Get(uint32(id))
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (db *DB) CreateMediaItem(item *MediaItem) (int64, error) {
	table, err := db.MediaItems()
	if err != nil {
		return 0, err
	}

	// Check for duplicates
	existing, _ := table.Filter(func(m MediaItem) bool {
		return m.ExternalSource == item.ExternalSource && m.ExternalID == item.ExternalID
	})

	if len(existing) > 0 {
		return int64(existing[0].ID), nil
	}

	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now()
	}
	item.UpdatedAt = time.Now()

	id, err := table.Insert(item)
	return int64(id), err
}

func (db *DB) UpdateMediaItem(item *MediaItem) error {
	table, err := db.MediaItems()
	if err != nil {
		return err
	}
	item.UpdatedAt = time.Now()
	return table.Update(item.ID, item)
}

func (db *DB) DeleteMediaItem(id int64) error {
	table, err := db.MediaItems()
	if err != nil {
		return err
	}
	return table.Delete(uint32(id))
}

func (db *DB) GetCachedResponse(key string) (string, error) {
	table, err := db.APICache()
	if err != nil {
		return "", err
	}

	items, err := table.Query("CacheKey", key)
	if err != nil || len(items) == 0 {
		return "", fmt.Errorf("not found")
	}

	cache := items[0]
	if !cache.ExpiresAt.IsZero() && time.Now().After(cache.ExpiresAt) {
		_ = table.Delete(cache.ID)
		return "", fmt.Errorf("expired")
	}

	return cache.Response, nil
}

func (db *DB) SetCachedResponse(key, response string, duration time.Duration) error {
	table, err := db.APICache()
	if err != nil {
		return err
	}

	// Remove old if exists
	existing, _ := table.Query("CacheKey", key)
	for _, item := range existing {
		_ = table.Delete(item.ID)
	}

	cache := &APICache{
		CacheKey:  key,
		Response:  response,
		ExpiresAt: time.Now().Add(duration),
		CreatedAt: time.Now(),
	}

	_, err = table.Insert(cache)
	return err
}

// Author methods

func (db *DB) Authors() (*embeddb.Table[Author], error) {
	db.mu.RLock()
	table := db.authors
	db.mu.RUnlock()
	if table != nil {
		return table, nil
	}

	core, err := db.getCore()
	if err != nil {
		return nil, err
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if db.authors != nil {
		return db.authors, nil
	}

	table, err = embeddb.Use[Author](core, "authors")
	if err != nil {
		return nil, err
	}
	db.authors = table
	return table, nil
}

func (db *DB) GetOrCreateAuthor(author *Author) (int64, error) {
	table, err := db.Authors()
	if err != nil {
		return 0, err
	}

	normalized := NormalizeName(author.Name)
	author.NameNormalized = normalized

	existing, _ := table.Filter(func(a Author) bool {
		return a.NameNormalized == normalized && a.ExternalSrc == author.ExternalSrc
	})

	if len(existing) > 0 {
		return int64(existing[0].ID), nil
	}

	if author.CreatedAt.IsZero() {
		author.CreatedAt = time.Now()
	}

	id, err := table.Insert(author)
	return int64(id), err
}

func (db *DB) SearchAuthors(query string, limit int) ([]Author, error) {
	table, err := db.Authors()
	if err != nil {
		return nil, err
	}

	normalized := NormalizeName(query)
	var results []Author
	count := 0

	table.Scan(func(a Author) bool {
		if strings.Contains(a.NameNormalized, normalized) {
			results = append(results, a)
			count++
		}
		return count < limit
	})

	return results, nil
}

// Link table stub or implementation
func (db *DB) BookAuthors() (*embeddb.Table[BookAuthor], error) {
	db.mu.RLock()
	table := db.bookAuthors
	db.mu.RUnlock()
	if table != nil {
		return table, nil
	}

	core, err := db.getCore()
	if err != nil {
		return nil, err
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if db.bookAuthors != nil {
		return db.bookAuthors, nil
	}

	table, err = embeddb.Use[BookAuthor](core, "book_authors")
	if err != nil {
		return nil, err
	}
	db.bookAuthors = table
	return table, nil
}

func (db *DB) LinkBookAuthor(bookID, authorID int64) error {
	table, err := db.BookAuthors()
	if err != nil {
		return err
	}

	// Check if already linked
	existing, _ := table.Filter(func(ba BookAuthor) bool {
		return ba.BookID == uint32(bookID) && ba.AuthorID == uint32(authorID)
	})

	if len(existing) > 0 {
		return nil
	}

	_, err = table.Insert(&BookAuthor{
		BookID:   uint32(bookID),
		AuthorID: uint32(authorID),
	})
	return err
}

func (db *DB) GetAuthorBooks(authorName string, limit, offset int) ([]MediaItem, error) {
	authorTable, _ := db.Authors()
	linkTable, _ := db.BookAuthors()
	mediaTable, _ := db.MediaItems()

	normalized := NormalizeName(authorName)

	authors, _ := authorTable.Query("NameNormalized", normalized)
	if len(authors) == 0 {
		return nil, nil
	}

	authorID := authors[0].ID

	links, _ := linkTable.Query("AuthorID", authorID)

	var results []MediaItem
	count := 0
	skip := offset

	for _, link := range links {
		item, err := mediaTable.Get(link.BookID)
		if err == nil {
			if skip > 0 {
				skip--
				continue
			}
			results = append(results, *item)
			count++
			if count >= limit {
				break
			}
		}
	}

	return results, nil
}

// Music methods

func (db *DB) MusicArtists() (*embeddb.Table[MusicArtist], error) {
	db.mu.RLock()
	table := db.musicArtists
	db.mu.RUnlock()
	if table != nil {
		return table, nil
	}

	core, err := db.getCore()
	if err != nil {
		return nil, err
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if db.musicArtists != nil {
		return db.musicArtists, nil
	}

	table, err = embeddb.Use[MusicArtist](core, "music_artists")
	if err != nil {
		return nil, err
	}
	db.musicArtists = table
	return table, nil
}

func (db *DB) GetOrCreateMusicArtist(artist *MusicArtist) (int64, error) {
	table, err := db.MusicArtists()
	if err != nil {
		return 0, err
	}

	normalized := NormalizeName(artist.Name)
	artist.NameNormalized = normalized

	existing, _ := table.Filter(func(a MusicArtist) bool {
		return a.NameNormalized == normalized && a.ExternalSrc == artist.ExternalSrc
	})

	if len(existing) > 0 {
		return int64(existing[0].ID), nil
	}

	if artist.CreatedAt.IsZero() {
		artist.CreatedAt = time.Now()
	}

	id, err := table.Insert(artist)
	return int64(id), err
}

func (db *DB) MusicAlbums() (*embeddb.Table[MusicAlbum], error) {
	db.mu.RLock()
	table := db.musicAlbums
	db.mu.RUnlock()
	if table != nil {
		return table, nil
	}

	core, err := db.getCore()
	if err != nil {
		return nil, err
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if db.musicAlbums != nil {
		return db.musicAlbums, nil
	}

	table, err = embeddb.Use[MusicAlbum](core, "music_albums")
	if err != nil {
		return nil, err
	}
	db.musicAlbums = table
	return table, nil
}

func (db *DB) GetOrCreateMusicAlbum(album *MusicAlbum) (int64, error) {
	table, err := db.MusicAlbums()
	if err != nil {
		return 0, err
	}

	normalized := NormalizeName(album.Title)
	album.TitleNormalized = normalized

	existing, _ := table.Filter(func(a MusicAlbum) bool {
		return a.TitleNormalized == normalized && a.ExternalSrc == album.ExternalSrc
	})

	if len(existing) > 0 {
		return int64(existing[0].ID), nil
	}

	if album.CreatedAt.IsZero() {
		album.CreatedAt = time.Now()
	}

	id, err := table.Insert(album)
	return int64(id), err
}

func (db *DB) MusicTracks() (*embeddb.Table[MusicTrack], error) {
	db.mu.RLock()
	table := db.musicTracks
	db.mu.RUnlock()
	if table != nil {
		return table, nil
	}

	core, err := db.getCore()
	if err != nil {
		return nil, err
	}

	db.mu.Lock()
	defer db.mu.Unlock()
	if db.musicTracks != nil {
		return db.musicTracks, nil
	}

	table, err = embeddb.Use[MusicTrack](core, "music_tracks")
	if err != nil {
		return nil, err
	}
	db.musicTracks = table
	return table, nil
}

func (db *DB) CreateMusicTrack(track *MusicTrack) (int64, error) {
	table, err := db.MusicTracks()
	if err != nil {
		return 0, err
	}

	if track.CreatedAt.IsZero() {
		track.CreatedAt = time.Now()
	}

	id, err := table.Insert(track)
	return int64(id), err
}

func (db *DB) SearchMusicArtists(query string, limit int) ([]MusicArtist, error) {
	table, err := db.MusicArtists()
	if err != nil {
		return nil, err
	}

	normalized := NormalizeName(query)
	var results []MusicArtist
	count := 0

	table.Scan(func(a MusicArtist) bool {
		if strings.Contains(a.NameNormalized, normalized) {
			results = append(results, a)
			count++
		}
		return count < limit
	})

	return results, nil
}

func (db *DB) GetArtistAlbums(artistName string, limit, offset int) ([]MusicAlbum, error) {
	artistTable, _ := db.MusicArtists()
	albumTable, _ := db.MusicAlbums()

	normalized := NormalizeName(artistName)

	artists, _ := artistTable.Query("NameNormalized", normalized)
	if len(artists) == 0 {
		return nil, nil
	}

	artistID := artists[0].ID

	albums, _ := albumTable.Query("ArtistID", artistID)

	var results []MusicAlbum
	count := 0
	skip := offset

	for _, album := range albums {
		if skip > 0 {
			skip--
			continue
		}
		results = append(results, album)
		count++
		if count >= limit {
			break
		}
	}

	return results, nil
}

func (db *DB) GetAlbumTracks(albumID int64) ([]MusicTrack, error) {
	table, err := db.MusicTracks()
	if err != nil {
		return nil, err
	}

	results, _ := table.Query("AlbumID", uint32(albumID))
	return results, nil
}

func (db *DB) CreateMusicTables() error {
	return nil
}
