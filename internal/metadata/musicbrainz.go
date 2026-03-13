package metadata

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"mediarr-server/internal/database"
)

// Force IPv6 resolver for MusicBrainz (IPv4 has TLS issues from this environment)
var musicBrainzTransport = &http.Transport{
	DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		ips, err := net.LookupIP(host)
		if err != nil {
			return nil, err
		}
		// Try IPv6 first (works better from this environment)
		var ipv6 string
		var ipv4 string
		for _, ip := range ips {
			if ip.To4() == nil && ipv6 == "" {
				ipv6 = ip.String()
			} else if ip.To4() != nil && ipv4 == "" {
				ipv4 = ip.String()
			}
		}
		dialer := &net.Dialer{}
		// Prefer IPv6 over IPv4
		if ipv6 != "" {
			tcpAddr, err := net.ResolveTCPAddr("tcp6", "["+ipv6+"]:"+port)
			if err == nil {
				return dialer.DialContext(ctx, "tcp6", tcpAddr.String())
			}
		}
		if ipv4 != "" {
			return dialer.DialContext(ctx, "tcp4", net.JoinHostPort(ipv4, port))
		}
		// Fallback to default
		return dialer.DialContext(ctx, network, addr)
	},
}

var musicBrainzClient = &http.Client{Transport: musicBrainzTransport, Timeout: 30 * time.Second}

type MusicBrainzProvider struct {
	userAgent    string
	clientID     string
	clientSecret string
	accessToken  string
	tokenExpiry  time.Time
	db           *database.DB
	mu           sync.Mutex
}

type MusicBrainzRecording struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	ArtistCredit []struct {
		Name   string `json:"name"`
		Artist struct {
			ID       string `json:"id"`
			Name     string `json:"name"`
			SortName string `json:"sort_name"`
		} `json:"artist"`
	} `json:"artist-credit"`
	Releases []struct {
		ID            string `json:"id"`
		Title         string `json:"title"`
		Date          string `json:"date"`
		Country       string `json:"country"`
		ReleaseType   string `json:"release-type"`
		Status        string `json:"status"`
		Barcode       string `json:"barcode"`
		CatalogNumber string `json:"catalog-number"`
		Label         string `json:"label"`
		Artist        struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"artist"`
		Media []struct {
			TrackCount int    `json:"track-count"`
			Format     string `json:"format"`
		} `json:"media"`
	} `json:"releases"`
	Tags []struct {
		Name string `json:"name"`
	} `json:"tags"`
}

type MusicBrainzRelease struct {
	ID            string `json:"id"`
	Title         string `json:"title"`
	Status        string `json:"status"`
	Date          string `json:"date"`
	Country       string `json:"country"`
	Barcode       string `json:"barcode"`
	CatalogNumber string `json:"catalog-number"`
	ReleaseType   string `json:"release-type"`
	Artist        struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		SortName string `json:"sort_name"`
	} `json:"artist"`
	Label struct {
		Name string `json:"name"`
	} `json:"label"`
	Genre string `json:"genre"`
	Media []struct {
		TrackCount int    `json:"track-count"`
		Format     string `json:"format"`
	} `json:"media"`
}

type MusicBrainzReleaseSearchResponse struct {
	Count    int                  `json:"count"`
	Releases []MusicBrainzRelease `json:"releases"`
}

type MusicBrainzSearchResponse struct {
	Count      int                    `json:"count"`
	Recordings []MusicBrainzRecording `json:"recordings"`
}

type MusicBrainzTokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

func NewMusicBrainzProvider() *MusicBrainzProvider {
	return &MusicBrainzProvider{
		userAgent:    "mediarr-server/1.0 (mediarr@example.com)",
		clientID:     os.Getenv("MUSICBRAINZ_CLIENT_ID"),
		clientSecret: os.Getenv("MUSICBRAINZ_CLIENT_SECRET"),
	}
}

func (p *MusicBrainzProvider) SetDB(db *database.DB) {
	p.db = db
}

func (p *MusicBrainzProvider) getAccessToken() (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.accessToken != "" && time.Now().Before(p.tokenExpiry) {
		return p.accessToken, nil
	}

	data := url.Values{}
	data.Set("client_id", p.clientID)
	data.Set("client_secret", p.clientSecret)
	data.Set("grant_type", "client_credentials")

	resp, err := musicBrainzClient.PostForm("https://musicbrainz.org/oauth2/token", data)
	if err != nil {
		return "", fmt.Errorf("failed to get access token: %w", err)
	}
	defer resp.Body.Close()

	var token MusicBrainzTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return "", fmt.Errorf("failed to decode token response: %w", err)
	}

	p.accessToken = token.AccessToken
	p.tokenExpiry = time.Now().Add(time.Duration(token.ExpiresIn-60) * time.Second)

	return p.accessToken, nil
}

func (p *MusicBrainzProvider) getAccessTokenSafe() string {
	token, err := p.getAccessToken()
	if err != nil {
		return ""
	}
	return token
}

func (p *MusicBrainzProvider) Search(query string) ([]database.MediaItem, error) {
	token := p.getAccessTokenSafe()

	// Use basic search without OAuth-dependent parameters if token fails
	searchURL := fmt.Sprintf("https://musicbrainz.org/ws/2/recording?query=%s&fmt=json&limit=25", url.QueryEscape(query))

	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", p.userAgent)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := musicBrainzClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to search music: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("musicbrainz returned status %d", resp.StatusCode)
	}

	var result MusicBrainzSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Save to database if db is set
	if p.db != nil {
		p.saveSearchResults(result.Recordings)
	}

	var items []database.MediaItem
	for _, recording := range result.Recordings {
		artist := ""
		if len(recording.ArtistCredit) > 0 {
			artist = recording.ArtistCredit[0].Name
		}

		year := 0
		releaseDate := ""
		if len(recording.Releases) > 0 {
			releaseDate = recording.Releases[0].Date
			if len(releaseDate) >= 4 {
				fmt.Sscanf(releaseDate, "%d", &year)
			}
		}

		var genres string
		if len(recording.Tags) > 0 {
			genres = recording.Tags[0].Name
		}

		items = append(items, database.MediaItem{
			Title:          fmt.Sprintf("%s - %s", artist, recording.Title),
			MediaType:      database.MediaTypeMusic,
			Year:           year,
			Description:    releaseDate,
			ExternalSource: "musicbrainz",
			ExternalID:     recording.ID,
			PosterURL:      "",
			Genres:         genres,
		})
	}

	return items, nil
}

func (p *MusicBrainzProvider) saveSearchResults(recordings []MusicBrainzRecording) {
	for _, recording := range recordings {
		// Save primary artist
		var primaryArtistID uint32 = 0
		if len(recording.ArtistCredit) > 0 && recording.ArtistCredit[0].Artist.ID != "" {
			artist := &database.MusicArtist{
				Name:        recording.ArtistCredit[0].Artist.Name,
				ExternalID:  recording.ArtistCredit[0].Artist.ID,
				ExternalSrc: "musicbrainz",
				SortName:    recording.ArtistCredit[0].Artist.SortName,
			}
			id, err := p.db.GetOrCreateMusicArtist(artist)
			if err == nil {
				primaryArtistID = uint32(id)
			}
		}

		// Save releases as albums
		for _, release := range recording.Releases {
			releaseType := ""
			if release.ReleaseType != "" {
				parts := strings.Split(release.ReleaseType, "-")
				if len(parts) > 0 {
					releaseType = parts[0]
				}
			}

			album := &database.MusicAlbum{
				Title:         release.Title,
				ArtistID:      primaryArtistID,
				ExternalID:    release.ID,
				ExternalSrc:   "musicbrainz",
				ReleaseType:   releaseType,
				ReleaseStatus: release.Status,
				ReleaseDate:   release.Date,
				Country:       release.Country,
				Barcode:       release.Barcode,
				CatalogNumber: release.CatalogNumber,
				Label:         release.Label,
			}

			id, err := p.db.GetOrCreateMusicAlbum(album)
			if err != nil {
				continue
			}
			albumID := uint32(id)

			// Save track
			if release.Media != nil && len(release.Media) > 0 {
				for i := 0; i < release.Media[0].TrackCount; i++ {
					track := &database.MusicTrack{
						Title:       recording.Title,
						ArtistID:    primaryArtistID,
						AlbumID:     albumID,
						TrackNumber: i + 1,
						DiscNumber:  1,
						ExternalID:  recording.ID,
						ExternalSrc: "musicbrainz",
					}
					p.db.CreateMusicTrack(track)
				}
			}
		}
	}
}

func (p *MusicBrainzProvider) GetByID(id string) (*database.MediaItem, error) {
	token := p.getAccessTokenSafe()

	url := fmt.Sprintf("https://musicbrainz.org/ws/2/recording/%s?fmt=json&inc=artist-credits+releases", id)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", p.userAgent)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := musicBrainzClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch music details: %w", err)
	}
	defer resp.Body.Close()

	var recording MusicBrainzRecording
	if err := json.NewDecoder(resp.Body).Decode(&recording); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	artist := ""
	if len(recording.ArtistCredit) > 0 {
		artist = recording.ArtistCredit[0].Name
	}

	releaseType := ""
	if len(recording.Releases) > 0 {
		releaseType = recording.Releases[0].ReleaseType
	}

	return &database.MediaItem{
		Title:          fmt.Sprintf("%s - %s (%s)", artist, recording.Title, releaseType),
		MediaType:      database.MediaTypeMusic,
		ExternalSource: "musicbrainz",
		ExternalID:     recording.ID,
	}, nil
}

func extractMBID(idOrURL string) string {
	parts := strings.Split(idOrURL, "/")
	return parts[len(parts)-1]
}

func parseYear(dateStr string) int {
	if len(dateStr) >= 4 {
		year, _ := strconv.Atoi(dateStr[:4])
		return year
	}
	return 0
}

func (p *MusicBrainzProvider) SearchReleases(query string) ([]database.MediaItem, error) {
	token := p.getAccessTokenSafe()

	searchURL := fmt.Sprintf("https://musicbrainz.org/ws/2/release-group?query=%s&fmt=json&limit=25&inc=releases", url.QueryEscape(query))

	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("User-Agent", p.userAgent)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := musicBrainzClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to search releases: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("musicbrainz returned status %d", resp.StatusCode)
	}

	var result struct {
		Count         int `json:"count"`
		ReleaseGroups []struct {
			ID           string `json:"id"`
			Title        string `json:"title"`
			ReleaseType  string `json:"primary-type"`
			ArtistCredit []struct {
				Artist struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				} `json:"artist"`
			} `json:"artist-credit"`
			Releases []struct {
				ID            string `json:"id"`
				Date          string `json:"date"`
				Country       string `json:"country"`
				Status        string `json:"status"`
				Barcode       string `json:"barcode"`
				Label         string `json:"label"`
				CatalogNumber string `json:"catalog-number"`
			} `json:"releases"`
		} `json:"release-groups"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Save releases to database
	if p.db != nil {
		for _, rg := range result.ReleaseGroups {
			var primaryArtistID uint32 = 0
			if len(rg.ArtistCredit) > 0 && rg.ArtistCredit[0].Artist.ID != "" {
				artist := &database.MusicArtist{
					Name:        rg.ArtistCredit[0].Artist.Name,
					ExternalID:  rg.ArtistCredit[0].Artist.ID,
					ExternalSrc: "musicbrainz",
				}
				id, err := p.db.GetOrCreateMusicArtist(artist)
				if err == nil {
					primaryArtistID = uint32(id)
				}
			}

			releaseType := ""
			if rg.ReleaseType != "" {
				releaseType = rg.ReleaseType
			}

			// Get release info from first release if available
			releaseDate := ""
			country := ""
			status := ""
			barcode := ""
			catalogNum := ""
			label := ""
			if len(rg.Releases) > 0 {
				releaseDate = rg.Releases[0].Date
				country = rg.Releases[0].Country
				status = rg.Releases[0].Status
				barcode = rg.Releases[0].Barcode
				catalogNum = rg.Releases[0].CatalogNumber
				label = rg.Releases[0].Label
			}

			album := &database.MusicAlbum{
				Title:         rg.Title,
				ArtistID:      primaryArtistID,
				ExternalID:    rg.ID,
				ExternalSrc:   "musicbrainz",
				ReleaseType:   releaseType,
				ReleaseStatus: status,
				ReleaseDate:   releaseDate,
				Country:       country,
				Barcode:       barcode,
				CatalogNumber: catalogNum,
				Label:         label,
			}

			id, err := p.db.GetOrCreateMusicAlbum(album)
			if err != nil {
				continue
			}
			albumID := uint32(id)

			// Create a placeholder track for the album
			track := &database.MusicTrack{
				Title:       rg.Title,
				ArtistID:    primaryArtistID,
				AlbumID:     albumID,
				TrackNumber: 1,
				ExternalID:  rg.ID,
				ExternalSrc: "musicbrainz",
			}
			p.db.CreateMusicTrack(track)
		}
	}

	var items []database.MediaItem
	for _, rg := range result.ReleaseGroups {
		artist := ""
		if len(rg.ArtistCredit) > 0 {
			artist = rg.ArtistCredit[0].Artist.Name
		}

		year := 0
		releaseDate := ""
		if len(rg.Releases) > 0 {
			releaseDate = rg.Releases[0].Date
			if len(releaseDate) >= 4 {
				fmt.Sscanf(releaseDate, "%d", &year)
			}
		}

		items = append(items, database.MediaItem{
			Title:          fmt.Sprintf("%s - %s (%s)", artist, rg.Title, rg.ReleaseType),
			MediaType:      database.MediaTypeMusic,
			Year:           year,
			Description:    releaseDate,
			ExternalSource: "musicbrainz",
			ExternalID:     rg.ID,
			Genres:         rg.ReleaseType,
		})
	}

	return items, nil
}
