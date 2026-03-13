package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	APIKeys  APIKeysConfig  `mapstructure:"api_keys"`
	Database DatabaseConfig `mapstructure:"database"`
	AI       AIConfig       `mapstructure:"ai"`
	Metadata MetadataConfig `mapstructure:"metadata"`
}

type ServerConfig struct {
	Port         string `mapstructure:"port"`
	ReadTimeout  string `mapstructure:"read_timeout"`
	WriteTimeout string `mapstructure:"write_timeout"`
}

type APIKeysConfig struct {
	TMDB        string `mapstructure:"tmdb"`
	OpenLibrary string `mapstructure:"openlibrary"`
	MusicBrainz string `mapstructure:"musicbrainz"`
	MyAnimeList string `mapstructure:"myanimelist"`
	OpenAI      string `mapstructure:"openai"`
	Anthropic   string `mapstructure:"anthropic"`
}

type DatabaseConfig struct {
	Path         string `mapstructure:"path"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}

type AIConfig struct {
	DefaultProvider string `mapstructure:"default_provider"`
	CacheDuration   string `mapstructure:"cache_duration"`
}

type MetadataConfig struct {
	CacheDuration   string `mapstructure:"cache_duration"`
	RateLimit       int    `mapstructure:"rate_limit"`
	RateLimitWindow string `mapstructure:"rate_limit_window"`
}

func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath(".")

	envPort := os.Getenv("PORT")
	if envPort != "" {
		viper.Set("server.port", envPort)
	}

	envTMDB := os.Getenv("TMDB_API_KEY")
	if envTMDB != "" {
		viper.Set("api_keys.tmdb", envTMDB)
	}

	envOpenAI := os.Getenv("OPENAI_API_KEY")
	if envOpenAI != "" {
		viper.Set("api_keys.openai", envOpenAI)
	}

	envAnthropic := os.Getenv("ANTHROPIC_API_KEY")
	if envAnthropic != "" {
		viper.Set("api_keys.anthropic", envAnthropic)
	}

	envDBPath := os.Getenv("DATABASE_PATH")
	if envDBPath != "" {
		viper.Set("database.path", envDBPath)
	}

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &config, nil
}
