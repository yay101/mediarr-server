package metadata

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"mediarr-server/internal/database"
)

type Provider interface {
	Search(query string) ([]database.MediaItem, error)
	GetByID(id string) (*database.MediaItem, error)
}

type Service struct {
	tmdbProvider        Provider
	openLibraryProvider Provider
	musicBrainzProvider Provider
	myanimelistProvider Provider
	db                  *database.DB
}

func NewService(db *database.DB, tmdbKey, malClientID, malClientSecret, malRedirectURL string) *Service {
	mbProvider := NewMusicBrainzProvider()
	mbProvider.SetDB(db)

	return &Service{
		db:                  db,
		tmdbProvider:        NewTMDBProvider(tmdbKey),
		openLibraryProvider: NewOpenLibraryProvider(),
		musicBrainzProvider: mbProvider,
		myanimelistProvider: NewMyAnimeListProvider(malClientID, malClientSecret, malRedirectURL),
	}
}

func (m *Service) Search(mediaType, query string) ([]database.MediaItem, error) {
	if mediaType == "all" {
		return m.SearchAll(query)
	}

	var items []database.MediaItem
	var err error

	switch mediaType {
	case "movie":
		items, err = m.tmdbProvider.Search(query)
	case "tv":
		tmdbProvider, ok := m.tmdbProvider.(*TMDBProvider)
		if !ok {
			return nil, fmt.Errorf("TMDB provider not available")
		}
		items, err = tmdbProvider.SearchTV(query)
	case "book":
		items, err = m.openLibraryProvider.Search(query)
	case "music":
		items, err = m.musicBrainzProvider.Search(query)
	case "manga":
		items, err = m.myanimelistProvider.Search(query)
	default:
		return nil, fmt.Errorf("unsupported media type: %s", mediaType)
	}

	return items, err
}

func (m *Service) SearchAll(query string) ([]database.MediaItem, error) {
	type result struct {
		items []database.MediaItem
		err   error
	}

	types := []string{"movie", "tv", "book", "music", "manga"}
	resChan := make(chan result, len(types))

	for _, t := range types {
		go func(mediaType string) {
			items, err := m.Search(mediaType, query)
			resChan <- result{items, err}
		}(t)
	}

	var allItems []database.MediaItem
	for i := 0; i < len(types); i++ {
		res := <-resChan
		if res.err == nil {
			allItems = append(allItems, res.items...)
		}
	}

	return allItems, nil
}

func (m *Service) GetByID(mediaType, id string) (*database.MediaItem, error) {
	switch mediaType {
	case "movie", "tv":
		return m.tmdbProvider.GetByID(id)
	case "book":
		return m.openLibraryProvider.GetByID(id)
	case "music":
		return m.musicBrainzProvider.GetByID(id)
	case "manga":
		return m.myanimelistProvider.GetByID(id)
	default:
		return nil, fmt.Errorf("unsupported media type: %s", mediaType)
	}
}

func (m *Service) SearchMusicReleases(query string) ([]database.MediaItem, error) {
	mbProvider, ok := m.musicBrainzProvider.(*MusicBrainzProvider)
	if !ok {
		return nil, fmt.Errorf("music provider not available")
	}
	return mbProvider.SearchReleases(query)
}

func (m *Service) GetCachedOrFetch(key string, fetch func() (string, error), duration time.Duration) (string, error) {
	cached, err := m.db.GetCachedResponse(key)
	if err == nil && cached != "" {
		return cached, nil
	}

	response, err := fetch()
	if err != nil {
		return "", err
	}

	m.db.SetCachedResponse(key, response, duration)
	return response, nil
}

func BuildSearchURL(baseURL string, params map[string]string) string {
	q := url.Values{}
	for k, v := range params {
		q.Add(k, v)
	}
	return baseURL + "?" + q.Encode()
}

func MakeRequest[T any](url string) (*T, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result T
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}
