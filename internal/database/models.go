package database

import (
	"regexp"
	"strings"
	"time"
)

func NormalizeName(name string) string {
	name = strings.ToLower(name)
	reg := regexp.MustCompile(`[^a-z0-9\s]`)
	name = reg.ReplaceAllString(name, "")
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
	ID             uint32    `db:"id,primary" json:"id"`
	Title          string    `db:"index" json:"title"`
	MediaType      MediaType `db:"index" json:"media_type"`
	Year           int       `db:"index" json:"year,omitempty"`
	Description    string    `json:"description,omitempty"`
	ExternalSource string    `db:"index" json:"external_source,omitempty"`
	ExternalID     string    `db:"index" json:"external_id,omitempty"`
	PosterURL      string    `json:"poster_url,omitempty"`
	Rating         float64   `json:"rating,omitempty"`
	Genres         string    `json:"genres,omitempty"`
	Metadata       string    `json:"metadata,omitempty"`
	CreatedAt      time.Time `db:"index" json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type APICache struct {
	ID        uint32    `db:"id,primary"`
	CacheKey  string    `db:"index,unique"`
	Response  string    `json:"response"`
	ExpiresAt time.Time `db:"index"`
	CreatedAt time.Time
}

type Setting struct {
	ID        uint32    `db:"id,primary"`
	Key       string    `db:"index,unique"`
	Value     string    `json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Author struct {
	ID             uint32 `db:"id,primary" json:"id"`
	Name           string `db:"index" json:"name"`
	NameNormalized string `db:"index" json:"name_normalized,omitempty"`
	ExternalID     string `db:"index" json:"external_id,omitempty"`
	ExternalSrc    string `db:"index" json:"external_src,omitempty"`
	Bio            string `json:"bio,omitempty"`
	AvatarURL      string `json:"avatar_url,omitempty"`
	WikiURL        string `json:"wiki_url,omitempty"`
	BirthDate      string `json:"birth_date,omitempty"`
	DeathDate      string `json:"death_date,omitempty"`
	CreatedAt      time.Time
}

type BookAuthor struct {
	ID       uint32 `db:"id,primary"`
	BookID   uint32 `db:"index"`
	AuthorID uint32 `db:"index"`
	Role     string
}

type MusicArtist struct {
	ID             uint32    `db:"id,primary" json:"id"`
	Name           string    `db:"index" json:"name"`
	NameNormalized string    `db:"index" json:"name_normalized,omitempty"`
	ExternalID     string    `db:"index" json:"external_id,omitempty"`
	ExternalSrc    string    `db:"index" json:"external_src,omitempty"`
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
	ID              uint32    `db:"id,primary" json:"id"`
	Title           string    `db:"index" json:"title"`
	TitleNormalized string    `db:"index" json:"title_normalized,omitempty"`
	ArtistID        uint32    `db:"index" json:"artist_id,omitempty"`
	ExternalID      string    `db:"index" json:"external_id,omitempty"`
	ExternalSrc     string    `db:"index" json:"external_src,omitempty"`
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
	ID          uint32    `db:"id,primary" json:"id"`
	Title       string    `db:"index" json:"title"`
	ArtistID    uint32    `db:"index" json:"artist_id,omitempty"`
	AlbumID     uint32    `db:"index" json:"album_id,omitempty"`
	TrackNumber int       `json:"track_number,omitempty"`
	DiscNumber  int       `json:"disc_number,omitempty"`
	Duration    int       `json:"duration,omitempty"`
	ExternalID  string    `db:"index" json:"external_id,omitempty"`
	ExternalSrc string    `db:"index" json:"external_src,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}
