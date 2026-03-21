package metadata

import (
	"mediarr-server/internal/database"
	"testing"
)

func TestConvertItemToStandard(t *testing.T) {
	item := database.MediaItem{
		Title:          "Inception",
		MediaType:      database.MediaTypeMovie,
		Year:           2010,
		Description:    "A thief who steals corporate secrets...",
		ExternalSource: "tmdb",
		ExternalID:     "27205",
		PosterURL:      "https://image.tmdb.org/t/p/w500/9gk7Fn9sVAsS9Te6B1pUQ9ZDv3V.jpg",
		Rating:         8.8,
		Genres:         "Action, Sci-Fi, Adventure",
	}

	meta := ConvertItemToStandard(item)

	if meta.Title != item.Title {
		t.Errorf("Expected title %s, got %s", item.Title, meta.Title)
	}
	if meta.Year != item.Year {
		t.Errorf("Expected year %d, got %d", item.Year, meta.Year)
	}
	if meta.Type != string(item.MediaType) {
		t.Errorf("Expected type %s, got %s", item.MediaType, meta.Type)
	}
	if meta.TMDBID != item.ExternalID {
		t.Errorf("Expected TMDBID %s, got %s", item.ExternalID, meta.TMDBID)
	}
	if meta.Poster == nil || meta.Poster.URL != item.PosterURL {
		t.Errorf("Expected poster URL %s", item.PosterURL)
	}
	if meta.Rating == nil || meta.Rating.Value != item.Rating {
		t.Errorf("Expected rating %f, got %f", item.Rating, meta.Rating.Value)
	}

	expectedGenres := []string{"Action", "Sci-Fi", "Adventure"}
	if len(meta.Genres) != len(expectedGenres) {
		t.Errorf("Expected %d genres, got %d", len(expectedGenres), len(meta.Genres))
	} else {
		for i, g := range expectedGenres {
			if meta.Genres[i] != g {
				t.Errorf("Expected genre %s, got %s", g, meta.Genres[i])
			}
		}
	}
}

func TestSplitAndTrim(t *testing.T) {
	cases := []struct {
		input    string
		sep      string
		expected []string
	}{
		{"a, b, c", ",", []string{"a", "b", "c"}},
		{"  apple ,  banana , cherry ", ",", []string{"apple", "banana", "cherry"}},
		{"one|two|three", "|", []string{"one", "two", "three"}},
		{"single", ",", []string{"single"}},
		{"", ",", nil},
	}

	for _, c := range cases {
		result := splitAndTrim(c.input, c.sep)
		if len(result) != len(c.expected) {
			t.Errorf("For input %q, expected %d parts, got %d", c.input, len(c.expected), len(result))
			continue
		}
		for i, v := range result {
			if v != c.expected[i] {
				t.Errorf("For input %q, expected part %d to be %q, got %q", c.input, i, c.expected[i], v)
			}
		}
	}
}
