package metadata

import "mediarr-server/internal/database"

type SearchRequest struct {
	Query    string `json:"query"`
	Type     string `json:"type"`
	Page     int    `json:"page,omitempty"`
	Limit    int    `json:"limit,omitempty"`
	Year     int    `json:"year,omitempty"`
	Language string `json:"language,omitempty"`
}

type SearchResponse struct {
	Items    []MediaMetadata `json:"items"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
	Source   string          `json:"source"`
}

type MediaMetadata struct {
	ID          string `json:"id"`
	ExternalID  string `json:"external_id"`
	ExternalSrc string `json:"external_src"`
	Type        string `json:"type"`
	Title       string `json:"title"`
	TitleSort   string `json:"title_sort,omitempty"`
	Year        int    `json:"year,omitempty"`
	Date        string `json:"date,omitempty"`
	Description string `json:"description,omitempty"`
	Synopsis    string `json:"synopsis,omitempty"`

	MediaSpecific interface{} `json:"media_specific,omitempty"`

	Poster   *ImageInfo `json:"poster,omitempty"`
	Backdrop *ImageInfo `json:"backdrop,omitempty"`
	Logo     *ImageInfo `json:"logo,omitempty"`

	Rating      *RatingInfo `json:"rating,omitempty"`
	RatingCount int         `json:"rating_count,omitempty"`

	Genres     []string `json:"genres,omitempty"`
	Tags       []string `json:"tags,omitempty"`
	Keywords   []string `json:"keywords,omitempty"`
	Categories []string `json:"categories,omitempty"`

	Credits  *CreditsInfo `json:"credits,omitempty"`
	Trailer  string       `json:"trailer_url,omitempty"`
	Homepage string       `json:"homepage,omitempty"`
	IMDBID   string       `json:"imdb_id,omitempty"`
	TMDBID   string       `json:"tmdb_id,omitempty"`
	Language string       `json:"language,omitempty"`
	Status   string       `json:"status,omitempty"`

	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

type ImageInfo struct {
	URL      string `json:"url"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
	Aspect   string `json:"aspect,omitempty"`
	Fallback bool   `json:"fallback,omitempty"`
}

type RatingInfo struct {
	Value  float64 `json:"value"`
	Source string  `json:"source"`
	Max    int     `json:"max,omitempty"`
	Votes  int     `json:"votes,omitempty"`
}

type CreditsInfo struct {
	Directors       []PersonCredit `json:"directors,omitempty"`
	Writers         []PersonCredit `json:"writers,omitempty"`
	Cast            []PersonCredit `json:"cast,omitempty"`
	Producers       []PersonCredit `json:"producers,omitempty"`
	Composers       []PersonCredit `json:"composers,omitempty"`
	Cinematographer string         `json:"cinematographer,omitempty"`
	Editor          string         `json:"editor,omitempty"`
}

type PersonCredit struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Role  string `json:"role,omitempty"`
	Order int    `json:"order,omitempty"`
	Image string `json:"image,omitempty"`
	Thumb string `json:"thumb,omitempty"`
}

type MovieMetadata struct {
	Collection     *CollectionInfo `json:"collection,omitempty"`
	Budget         int64           `json:"budget,omitempty"`
	Revenue        int64           `json:"revenue,omitempty"`
	Runtime        int             `json:"runtime,omitempty"`
	Tagline        string          `json:"tagline,omitempty"`
	Studio         string          `json:"studio,omitempty"`
	Country        string          `json:"country,omitempty"`
	Certification  string          `json:"certification,omitempty"`
	ReleaseInfo    *ReleaseInfo    `json:"release_info,omitempty"`
	Version        string          `json:"version,omitempty"`
	Chapters       int             `json:"chapters,omitempty"`
	AbsoluteNumber int             `json:"absolute_number,omitempty"`
}

type TVShowMetadata struct {
	ShowType       string       `json:"show_type,omitempty"`
	EpisodeRunTime []int        `json:"episode_run_time,omitempty"`
	Networks       []string     `json:"networks,omitempty"`
	EpisodeCount   int          `json:"episode_count,omitempty"`
	SeasonCount    int          `json:"season_count,omitempty"`
	EpisodeInfo    *EpisodeInfo `json:"episode_info,omitempty"`
	InProduction   bool         `json:"in_production,omitempty"`
	LastAirDate    string       `json:"last_air_date,omitempty"`
	NextAirDate    string       `json:"next_air_date,omitempty"`
	ContentRating  string       `json:"content_rating,omitempty"`
}

type EpisodeInfo struct {
	SeasonNumber  int `json:"season_number,omitempty"`
	EpisodeNumber int `json:"episode_number,omitempty"`
	TotalEpisodes int `json:"total_episodes,omitempty"`
}

type SeasonInfo struct {
	ID           string `json:"id"`
	Number       int    `json:"number"`
	Title        string `json:"title,omitempty"`
	Description  string `json:"description,omitempty"`
	Poster       string `json:"poster,omitempty"`
	EpisodeCount int    `json:"episode_count,omitempty"`
	AirDate      string `json:"air_date,omitempty"`
}

type CollectionInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Poster   string `json:"poster,omitempty"`
	Backdrop string `json:"backdrop,omitempty"`
}

type ReleaseInfo struct {
	Theatrical string `json:"theatrical,omitempty"`
	Digital    string `json:"digital,omitempty"`
	Physical   string `json:"physical,omitempty"`
	Country    string `json:"country,omitempty"`
	Platform   string `json:"platform,omitempty"`
}

type BookMetadata struct {
	ISBN         string         `json:"isbn,omitempty"`
	ISBN13       string         `json:"isbn13,omitempty"`
	ASIN         string         `json:"asin,omitempty"`
	Publishers   []string       `json:"publishers,omitempty"`
	PublishDate  string         `json:"publish_date,omitempty"`
	PageCount    int            `json:"page_count,omitempty"`
	Format       string         `json:"format,omitempty"`
	Edition      string         `json:"edition,omitempty"`
	Language     string         `json:"language,omitempty"`
	ISBN10       string         `json:"isbn10,omitempty"`
	LCControlNum string         `json:"lc_control_num,omitempty"`
	OCLC         string         `json:"oclc,omitempty"`
	Authors      []AuthorInfo   `json:"authors,omitempty"`
	Subjects     []string       `json:"subjects,omitempty"`
	Illustrators []PersonCredit `json:"illustrators,omitempty"`
	Translators  []PersonCredit `json:"translators,omitempty"`
	ForewordBy   string         `json:"foreword_by,omitempty"`
	AfterwordBy  string         `json:"afterword_by,omitempty"`
	EditionNotes string         `json:"edition_notes,omitempty"`
	Dimensions   string         `json:"dimensions,omitempty"`
	Weight       string         `json:"weight,omitempty"`
}

type AuthorInfo struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Bio    string `json:"bio,omitempty"`
	URL    string `json:"url,omitempty"`
	Avatar string `json:"avatar,omitempty"`
}

type MusicMetadata struct {
	Album          string         `json:"album,omitempty"`
	AlbumArtist    string         `json:"album_artist,omitempty"`
	Artists        []string       `json:"artists,omitempty"`
	Composer       string         `json:"composer,omitempty"`
	TrackNumber    int            `json:"track_number,omitempty"`
	DiscNumber     int            `json:"disc_number,omitempty"`
	Duration       int            `json:"duration,omitempty"`
	TrackCount     int            `json:"track_count,omitempty"`
	DiscCount      int            `json:"disc_count,omitempty"`
	AlbumGenre     string         `json:"album_genre,omitempty"`
	ReleaseType    string         `json:"release_type,omitempty"`
	ReleaseDate    string         `json:"release_date,omitempty"`
	Label          string         `json:"label,omitempty"`
	AlbumStatus    string         `json:"album_status,omitempty"`
	AlbumType      string         `json:"album_type,omitempty"`
	CatalogNum     string         `json:"catalog_num,omitempty"`
	Barcode        string         `json:"barcode,omitempty"`
	ISRC           string         `json:"isrc,omitempty"`
	ASIN           string         `json:"asin,omitempty"`
	MusicBrainzID  string         `json:"musicbrainz_id,omitempty"`
	RecordingID    string         `json:"recording_id,omitempty"`
	ReleaseGroupID string         `json:"release_group_id,omitempty"`
	TrackMetadata  *TrackMetadata `json:"track_metadata,omitempty"`
	Media          string         `json:"media,omitempty"`
}

type TrackMetadata struct {
	TrackMBID     string `json:"track_mbid,omitempty"`
	ArtistMBID    string `json:"artist_mbid,omitempty"`
	AlbumMBID     string `json:"album_mbid,omitempty"`
	ReleaseMBID   string `json:"release_mbid,omitempty"`
	RecordingMBID string `json:"recording_mbid,omitempty"`
	WorkMBID      string `json:"work_mbid,omitempty"`
}

type MangaMetadata struct {
	Serialization      string              `json:"serialization,omitempty"`
	Authors            []AuthorInfo        `json:"authors,omitempty"`
	Artists            []AuthorInfo        `json:"artists,omitempty"`
	Status             string              `json:"status,omitempty"`
	StatusReason       string              `json:"status_reason,omitempty"`
	Volumes            int                 `json:"volumes,omitempty"`
	Chapters           int                 `json:"chapters,omitempty"`
	PublishedStart     string              `json:"published_start,omitempty"`
	PublishedEnd       string              `json:"published_end,omitempty"`
	Rating             string              `json:"rating,omitempty"`
	SerializationLinks []SerializationLink `json:"serialization_links,omitempty"`
	Adaptations        []string            `json:"adaptations,omitempty"`
	Related            []RelatedManga      `json:"related,omitempty"`
	Alternate          []string            `json:"alternate,omitempty"`
	Type               string              `json:"type,omitempty"`
	Demographic        string              `json:"demographic,omitempty"`
}

type SerializationLink struct {
	Magazine string `json:"magazine,omitempty"`
	Issue    string `json:"issue,omitempty"`
}

type RelatedManga struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Relation string `json:"relation"`
	ImageURL string `json:"image_url,omitempty"`
}

func ConvertToStandard(items []database.MediaItem) []MediaMetadata {
	var result []MediaMetadata
	for _, item := range items {
		result = append(result, ConvertItemToStandard(item))
	}
	return result
}

func ConvertItemToStandard(item database.MediaItem) MediaMetadata {
	meta := MediaMetadata{
		ExternalID:  item.ExternalID,
		ExternalSrc: item.ExternalSource,
		Type:        string(item.MediaType),
		Title:       item.Title,
		Year:        item.Year,
		Description: item.Description,
		Genres:      parseGenres(item.Genres),
	}

	if item.ExternalSource == "tmdb" {
		meta.TMDBID = item.ExternalID
	}

	if item.PosterURL != "" {
		meta.Poster = &ImageInfo{URL: item.PosterURL}
	}
	if item.Rating > 0 {
		meta.Rating = &RatingInfo{Value: item.Rating, Source: item.ExternalSource, Max: 10}
	}

	return meta
}

func parseGenres(genres string) []string {
	if genres == "" {
		return nil
	}
	var result []string
	for _, g := range splitAndTrim(genres, ",") {
		result = append(result, g)
	}
	return result
}

func splitAndTrim(s, sep string) []string {
	parts := []string{s}
	if sep != "" {
		parts = make([]string, 0)
		current := ""
		for _, c := range s {
			if string(c) == sep {
				if current != "" {
					parts = append(parts, current)
					current = ""
				}
			} else {
				current += string(c)
			}
		}
		if current != "" {
			parts = append(parts, current)
		}
	}
	var result []string
	for _, p := range parts {
		trimmed := ""
		for _, c := range p {
			if c != ' ' {
				trimmed += string(c)
			}
		}
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
