package metadata

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"mediarr-server/internal/database"
)

type TMDBProvider struct {
	apiKey string
}

var tmdbGenreMap = map[int]string{
	10759: "Action & Adventure",
	16:    "Animation",
	35:    "Comedy",
	80:    "Crime",
	99:    "Documentary",
	18:    "Drama",
	10751: "Family",
	10762: "Kids",
	10763: "News",
	10764: "Reality",
	10765: "Sci-Fi & Fantasy",
	10766: "Soap",
	10767: "Talk",
	10768: "War & Politics",
	37:    "Western",
	28:    "Action",
	12:    "Adventure",
	14:    "Fantasy",
	36:    "History",
	27:    "Horror",
	10402: "Music",
	9648:  "Mystery",
	878:   "Science Fiction",
	10770: "TV Movie",
	53:    "War",
	10752: "War",
	10749: "Romance",
	10771: "News",
	10773: "Sci-Fi & Fantasy",
}

type TMDBMovie struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Overview    string  `json:"overview"`
	PosterPath  string  `json:"poster_path"`
	VoteAverage float64 `json:"vote_average"`
	ReleaseDate string  `json:"release_date"`
	MediaType   string  `json:"media_type"`
	GenreIDs    []int   `json:"genre_ids"`
}

type TMDBTV struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	Overview     string  `json:"overview"`
	PosterPath   string  `json:"poster_path"`
	VoteAverage  float64 `json:"vote_average"`
	FirstAirDate string  `json:"first_air_date"`
	MediaType    string  `json:"media_type"`
	GenreIDs     []int   `json:"genre_ids"`
}

type TMDBSearchResponse struct {
	Results      []TMDBMovie `json:"results"`
	TotalResults int         `json:"total_results"`
}

type TMDBSearchTVResponse struct {
	Results      []TMDBTV `json:"results"`
	TotalResults int      `json:"total_results"`
}

func NewTMDBProvider(apiKey string) *TMDBProvider {
	if apiKey == "" {
		apiKey = os.Getenv("TMDB_API_KEY")
	}
	return &TMDBProvider{
		apiKey: apiKey,
	}
}

func (p *TMDBProvider) Search(query string) ([]database.MediaItem, error) {
	if p.apiKey == "" {
		return nil, fmt.Errorf("TMDB API key not configured")
	}

	url := fmt.Sprintf("https://api.themoviedb.org/3/search/movie?api_key=%s&query=%s", p.apiKey, query)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to search movies: %w", err)
	}
	defer resp.Body.Close()

	var result TMDBSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	var items []database.MediaItem
	for _, movie := range result.Results {
		year := 0
		if len(movie.ReleaseDate) >= 4 {
			year, _ = strconv.Atoi(movie.ReleaseDate[:4])
		}

		var genres []string
		for _, gid := range movie.GenreIDs {
			if g, ok := tmdbGenreMap[gid]; ok {
				genres = append(genres, g)
			}
		}
		genresStr := ""
		if len(genres) > 0 {
			genresStr = genres[0]
			if len(genres) > 1 {
				genresStr = genres[0] + ", " + genres[1]
			}
		}

		items = append(items, database.MediaItem{
			Title:          movie.Title,
			MediaType:      database.MediaTypeMovie,
			Year:           year,
			Description:    movie.Overview,
			ExternalSource: "tmdb",
			ExternalID:     strconv.Itoa(movie.ID),
			PosterURL:      "https://image.tmdb.org/t/p/w500" + movie.PosterPath,
			Rating:         movie.VoteAverage,
			Genres:         genresStr,
		})
	}

	return items, nil
}

func (p *TMDBProvider) SearchTV(query string) ([]database.MediaItem, error) {
	if p.apiKey == "" {
		return nil, fmt.Errorf("TMDB API key not configured")
	}

	url := fmt.Sprintf("https://api.themoviedb.org/3/search/tv?api_key=%s&query=%s", p.apiKey, query)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to search TV: %w", err)
	}
	defer resp.Body.Close()

	var result TMDBSearchTVResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	var items []database.MediaItem
	for _, tv := range result.Results {
		year := 0
		if len(tv.FirstAirDate) >= 4 {
			year, _ = strconv.Atoi(tv.FirstAirDate[:4])
		}

		var genres []string
		for _, gid := range tv.GenreIDs {
			if g, ok := tmdbGenreMap[gid]; ok {
				genres = append(genres, g)
			}
		}
		genresStr := ""
		if len(genres) > 0 {
			genresStr = genres[0]
			if len(genres) > 1 {
				genresStr = genres[0] + ", " + genres[1]
			}
		}

		items = append(items, database.MediaItem{
			Title:          tv.Name,
			MediaType:      database.MediaTypeTV,
			Year:           year,
			Description:    tv.Overview,
			ExternalSource: "tmdb",
			ExternalID:     strconv.Itoa(tv.ID),
			PosterURL:      "https://image.tmdb.org/t/p/w500" + tv.PosterPath,
			Rating:         tv.VoteAverage,
			Genres:         genresStr,
		})
	}

	return items, nil
}

func (p *TMDBProvider) GetByID(id string) (*database.MediaItem, error) {
	if p.apiKey == "" {
		return nil, fmt.Errorf("TMDB API key not configured")
	}

	movieID, err := strconv.Atoi(id)
	if err != nil {
		return nil, fmt.Errorf("invalid movie ID: %w", err)
	}

	url := fmt.Sprintf("https://api.themoviedb.org/3/movie/%d?api_key=%s", movieID, p.apiKey)

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch movie details: %w", err)
	}
	defer resp.Body.Close()

	var movie TMDBMovie
	if err := json.NewDecoder(resp.Body).Decode(&movie); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	year := 0
	if len(movie.ReleaseDate) >= 4 {
		year, _ = strconv.Atoi(movie.ReleaseDate[:4])
	}

	return &database.MediaItem{
		Title:          movie.Title,
		MediaType:      database.MediaTypeMovie,
		Year:           year,
		Description:    movie.Overview,
		ExternalSource: "tmdb",
		ExternalID:     strconv.Itoa(movie.ID),
		PosterURL:      "https://image.tmdb.org/t/p/w500" + movie.PosterPath,
		Rating:         movie.VoteAverage,
	}, nil
}
