package database

import (
	"time"
)

type MusicArtist struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	NameNormalized string    `json:"name_normalized,omitempty"`
	ExternalID     string    `json:"external_id,omitempty"`
	ExternalSrc    string    `json:"external_src,omitempty"`
	SortName       string    `json:"sort_name,omitempty"`
	Type           string    `json:"type,omitempty"`
	Country        string    `json:"country,omitempty"`
	BeginYear      int       `json:"begin_year,omitempty"`
	EndYear        int       `json:"end_year,omitempty"`
	Disambiguation string    `json:"disambiguation,omitempty"`
	AvatarURL      string    `json:"avatar_url,omitempty"`
	WikiURL        string    `json:"wiki_url,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type MusicAlbum struct {
	ID              int64     `json:"id"`
	Title           string    `json:"title"`
	TitleNormalized string    `json:"title_normalized,omitempty"`
	ArtistID        int64     `json:"artist_id,omitempty"`
	ExternalID      string    `json:"external_id,omitempty"`
	ExternalSrc     string    `json:"external_src,omitempty"`
	ReleaseType     string    `json:"release_type,omitempty"`
	ReleaseStatus   string    `json:"release_status,omitempty"`
	ReleaseDate     string    `json:"release_date,omitempty"`
	Country         string    `json:"country,omitempty"`
	Barcode         string    `json:"barcode,omitempty"`
	CatalogNumber   string    `json:"catalog_number,omitempty"`
	Label           string    `json:"label,omitempty"`
	Genre           string    `json:"genre,omitempty"`
	CoverURL        string    `json:"cover_url,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type MusicTrack struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	ArtistID    int64     `json:"artist_id,omitempty"`
	AlbumID     int64     `json:"album_id,omitempty"`
	TrackNumber int       `json:"track_number,omitempty"`
	DiscNumber  int       `json:"disc_number,omitempty"`
	Duration    int       `json:"duration,omitempty"`
	ExternalID  string    `json:"external_id,omitempty"`
	ExternalSrc string    `json:"external_src,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// Music DB methods - these extend the main DB
func (db *DB) CreateMusicTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS music_artists (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			name_normalized TEXT NOT NULL,
			external_id TEXT,
			external_src TEXT,
			sort_name TEXT,
			type TEXT,
			country TEXT,
			begin_year INTEGER,
			end_year INTEGER,
			disambiguation TEXT,
			avatar_url TEXT,
			wiki_url TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_music_artists_name ON music_artists(name)`,
		`CREATE INDEX IF NOT EXISTS idx_music_artists_name_norm ON music_artists(name_normalized)`,
		`CREATE TABLE IF NOT EXISTS music_albums (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			title_normalized TEXT NOT NULL,
			artist_id INTEGER,
			external_id TEXT,
			external_src TEXT,
			release_type TEXT,
			release_status TEXT,
			release_date TEXT,
			country TEXT,
			barcode TEXT,
			catalog_number TEXT,
			label TEXT,
			genre TEXT,
			cover_url TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (artist_id) REFERENCES music_artists(id) ON DELETE SET NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_music_albums_title ON music_albums(title)`,
		`CREATE INDEX IF NOT EXISTS idx_music_albums_title_norm ON music_albums(title_normalized)`,
		`CREATE TABLE IF NOT EXISTS music_tracks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			artist_id INTEGER,
			album_id INTEGER,
			track_number INTEGER,
			disc_number INTEGER,
			duration INTEGER,
			external_id TEXT,
			external_src TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (artist_id) REFERENCES music_artists(id) ON DELETE SET NULL,
			FOREIGN KEY (album_id) REFERENCES music_albums(id) ON DELETE SET NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_music_tracks_album ON music_tracks(album_id)`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return err
		}
	}
	return nil
}

func (db *DB) GetOrCreateMusicArtist(artist *MusicArtist) (int64, error) {
	normalized := NormalizeName(artist.Name)
	artist.NameNormalized = normalized

	var existingID int64
	err := db.QueryRow("SELECT id FROM music_artists WHERE name_normalized = ? AND external_src = ?", normalized, artist.ExternalSrc).Scan(&existingID)
	if err == nil {
		return existingID, nil
	}

	result, err := db.Exec("INSERT INTO music_artists (name, name_normalized, external_id, external_src, sort_name, type, country, begin_year, end_year, disambiguation, avatar_url, wiki_url) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		artist.Name, artist.NameNormalized, artist.ExternalID, artist.ExternalSrc, artist.SortName, artist.Type, artist.Country, artist.BeginYear, artist.EndYear, artist.Disambiguation, artist.AvatarURL, artist.WikiURL)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (db *DB) GetOrCreateMusicAlbum(album *MusicAlbum) (int64, error) {
	normalized := NormalizeName(album.Title)
	album.TitleNormalized = normalized

	var existingID int64
	err := db.QueryRow("SELECT id FROM music_albums WHERE title_normalized = ? AND external_src = ?", normalized, album.ExternalSrc).Scan(&existingID)
	if err == nil {
		return existingID, nil
	}

	result, err := db.Exec("INSERT INTO music_albums (title, title_normalized, artist_id, external_id, external_src, release_type, release_status, release_date, country, barcode, catalog_number, label, genre, cover_url) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		album.Title, album.TitleNormalized, album.ArtistID, album.ExternalID, album.ExternalSrc, album.ReleaseType, album.ReleaseStatus, album.ReleaseDate, album.Country, album.Barcode, album.CatalogNumber, album.Label, album.Genre, album.CoverURL)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (db *DB) CreateMusicTrack(track *MusicTrack) (int64, error) {
	result, err := db.Exec("INSERT INTO music_tracks (title, artist_id, album_id, track_number, disc_number, duration, external_id, external_src) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		track.Title, track.ArtistID, track.AlbumID, track.TrackNumber, track.DiscNumber, track.Duration, track.ExternalID, track.ExternalSrc)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (db *DB) SearchMusicArtists(query string, limit int) ([]MusicArtist, error) {
	if limit == 0 {
		limit = 20
	}
	normalized := NormalizeName(query)
	rows, err := db.Query("SELECT id, name, name_normalized, external_id, external_src, sort_name, type, country, begin_year, end_year, disambiguation, avatar_url, wiki_url, created_at FROM music_artists WHERE name_normalized LIKE ? ORDER BY name LIMIT ?", "%"+normalized+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var artists []MusicArtist
	for rows.Next() {
		var a MusicArtist
		err := rows.Scan(&a.ID, &a.Name, &a.NameNormalized, &a.ExternalID, &a.ExternalSrc, &a.SortName, &a.Type, &a.Country, &a.BeginYear, &a.EndYear, &a.Disambiguation, &a.AvatarURL, &a.WikiURL, &a.CreatedAt)
		if err != nil {
			return nil, err
		}
		artists = append(artists, a)
	}
	return artists, nil
}

func (db *DB) GetArtistAlbums(artistName string, limit, offset int) ([]MusicAlbum, error) {
	if limit == 0 {
		limit = 20
	}
	normalized := NormalizeName(artistName)
	rows, err := db.Query(`
		SELECT a.id, a.title, a.title_normalized, a.artist_id, a.external_id, a.external_src, a.release_type, a.release_status, a.release_date, a.country, a.barcode, a.catalog_number, a.label, a.genre, a.cover_url, a.created_at
		FROM music_albums a
		JOIN music_artists ar ON a.artist_id = ar.id
		WHERE ar.name_normalized = ?
		ORDER BY a.release_date DESC
		LIMIT ? OFFSET ?`, normalized, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var albums []MusicAlbum
	for rows.Next() {
		var a MusicAlbum
		err := rows.Scan(&a.ID, &a.Title, &a.TitleNormalized, &a.ArtistID, &a.ExternalID, &a.ExternalSrc, &a.ReleaseType, &a.ReleaseStatus, &a.ReleaseDate, &a.Country, &a.Barcode, &a.CatalogNumber, &a.Label, &a.Genre, &a.CoverURL, &a.CreatedAt)
		if err != nil {
			return nil, err
		}
		albums = append(albums, a)
	}
	return albums, nil
}

func (db *DB) GetAlbumTracks(albumID int64) ([]MusicTrack, error) {
	rows, err := db.Query("SELECT id, title, artist_id, album_id, track_number, disc_number, duration, external_id, external_src, created_at FROM music_tracks WHERE album_id = ? ORDER BY disc_number, track_number", albumID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tracks []MusicTrack
	for rows.Next() {
		var t MusicTrack
		err := rows.Scan(&t.ID, &t.Title, &t.ArtistID, &t.AlbumID, &t.TrackNumber, &t.DiscNumber, &t.Duration, &t.ExternalID, &t.ExternalSrc, &t.CreatedAt)
		if err != nil {
			return nil, err
		}
		tracks = append(tracks, t)
	}
	return tracks, nil
}
