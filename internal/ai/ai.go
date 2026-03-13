package ai

import (
	"encoding/json"
	"fmt"

	"mediarr-server/internal/database"
)

type Provider interface {
	Deduplicate(items []database.MediaItem) ([]database.MediaItem, error)
	AnalyzeMetadata(item *database.MediaItem) (string, error)
}

type Service struct {
	openaiProvider    Provider
	anthropicProvider Provider
	localProvider     Provider
	defaultProvider   string
}

func NewService() *Service {
	return &Service{
		openaiProvider:    NewOpenAIProvider(),
		anthropicProvider: NewAnthropicProvider(),
		localProvider:     NewLocalProvider(),
		defaultProvider:   "openai",
	}
}

func (ai *Service) Deduplicate(providerName string, items []database.MediaItem) ([]database.MediaItem, error) {
	if len(items) <= 1 {
		return items, nil
	}

	var result []database.MediaItem
	var err error

	switch providerName {
	case "openai":
		result, err = ai.openaiProvider.Deduplicate(items)
	case "anthropic":
		result, err = ai.anthropicProvider.Deduplicate(items)
	case "local":
		result, err = ai.localProvider.Deduplicate(items)
	default:
		result, err = ai.openaiProvider.Deduplicate(items)
	}

	return result, err
}

func (ai *Service) AnalyzeMetadata(providerName string, item *database.MediaItem) (string, error) {
	switch providerName {
	case "openai":
		return ai.openaiProvider.AnalyzeMetadata(item)
	case "anthropic":
		return ai.anthropicProvider.AnalyzeMetadata(item)
	case "local":
		return ai.localProvider.AnalyzeMetadata(item)
	default:
		return ai.openaiProvider.AnalyzeMetadata(item)
	}
}

func ItemsToJSON(items []database.MediaItem) (string, error) {
	data, err := json.Marshal(items)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func JsonToItems(jsonStr string) ([]database.MediaItem, error) {
	var items []database.MediaItem
	err := json.Unmarshal([]byte(jsonStr), &items)
	if err != nil {
		return nil, err
	}
	return items, nil
}
