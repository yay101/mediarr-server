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

type AnthropicProvider struct {
	apiKey string
}

func NewAnthropicProvider() *AnthropicProvider {
	return &AnthropicProvider{
		apiKey: os.Getenv("ANTHROPIC_API_KEY"),
	}
}

func (p *AnthropicProvider) Deduplicate(items []database.MediaItem) ([]database.MediaItem, error) {
	if p.apiKey == "" {
		return nil, fmt.Errorf("Anthropic API key not configured")
	}

	jsonString, err := ai.ItemsToJSON(items)
	if err != nil {
		return nil, err
	}

	requestBody := map[string]interface{}{
		"model":      "claude-3-haiku-20240307",
		"max_tokens": 1024,
		"system":     "You are a metadata deduplication assistant. Return a deduplicated JSON array of media items.",
		"messages": []map[string]string{
			{"role": "user", "content": "Please identify duplicates in these media items and return a deduplicated list as JSON array: " + jsonString},
		},
	}

	bodyBytes, _ := json.Marshal(requestBody)
	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to deduplicate items: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return items, nil
	}

	if len(result.Content) == 0 {
		return items, nil
	}

	deduplicated, err := ai.JsonToItems(result.Content[0].Text)
	if err != nil {
		return items, nil
	}

	return deduplicated, nil
}

func (p *AnthropicProvider) AnalyzeMetadata(item *database.MediaItem) (string, error) {
	if p.apiKey == "" {
		return "", fmt.Errorf("Anthropic API key not configured")
	}

	requestBody := map[string]interface{}{
		"model":      "claude-3-haiku-20240307",
		"max_tokens": 1024,
		"system":     "You are a metadata analysis assistant.",
		"messages": []map[string]string{
			{"role": "user", "content": "Analyze this media item and provide additional metadata insights: Title: " + item.Title + ", Type: " + string(item.MediaType)},
		},
	}

	bodyBytes, _ := json.Marshal(requestBody)
	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to analyze metadata: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if len(result.Content) == 0 {
		return "", nil
	}

	return result.Content[0].Text, nil
}
