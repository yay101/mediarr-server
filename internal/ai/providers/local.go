package providers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"mediarr-server/internal/ai"
	"mediarr-server/internal/database"
)

type LocalProvider struct {
	endpoint string
}

func NewLocalProvider() *LocalProvider {
	endpoint := os.Getenv("LOCAL_LLM_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://localhost:11434/api/generate"
	}
	return &LocalProvider{
		endpoint: endpoint,
	}
}

func (p *LocalProvider) Deduplicate(items []database.MediaItem) ([]database.MediaItem, error) {
	if len(items) <= 1 {
		return items, nil
	}

	jsonString, err := ai.ItemsToJSON(items)
	if err != nil {
		return nil, err
	}

	prompt := fmt.Sprintf(`You are a metadata deduplication assistant. Analyze these media items and identify duplicates. Return a deduplicated JSON array of unique items. Items: %s`, jsonString)

	requestBody := map[string]interface{}{
		"model":   "llama2",
		"prompt":  prompt,
		"stream":  false,
		"options": map[string]interface{}{"temperature": 0.3},
	}

	bodyBytes, _ := json.Marshal(requestBody)
	resp, err := http.Post(p.endpoint, "application/json", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to deduplicate items: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return items, nil
	}

	deduplicated, err := ai.JsonToItems(result.Response)
	if err != nil {
		return items, nil
	}

	return deduplicated, nil
}

func (p *LocalProvider) AnalyzeMetadata(item *database.MediaItem) (string, error) {
	prompt := fmt.Sprintf(`Analyze this media item and provide additional metadata insights: Title: %s, Type: %s, Year: %d, Description: %s`, item.Title, item.MediaType, item.Year, item.Description)

	requestBody := map[string]interface{}{
		"model":  "llama2",
		"prompt": prompt,
		"stream": false,
	}

	bodyBytes, _ := json.Marshal(requestBody)
	resp, err := http.Post(p.endpoint, "application/json", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("failed to analyze metadata: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	return result.Response, nil
}
