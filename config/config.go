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
	AdminKey     string `mapstructure:"admin_key"`
}

type APIKeysConfig struct {
	TMDB            string `mapstructure:"tmdb"`
	OpenLibrary     string `mapstructure:"openlibrary"`
	MusicBrainz     string `mapstructure:"musicbrainz"`
	MALClientID     string `mapstructure:"mal_client_id"`
	MALClientSecret string `mapstructure:"mal_client_secret"`
	MALRedirectURL  string `mapstructure:"mal_redirect_url"`
	OpenAI          string `mapstructure:"openai"`
	Anthropic       string `mapstructure:"anthropic"`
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

type DBProvider interface {
	GetSetting(key string) (string, error)
	SetSetting(key, value string) error
}

func (c *Config) LoadFromDB(db DBProvider) error {
	if val, err := db.GetSetting("api_keys.tmdb"); err == nil {
		c.APIKeys.TMDB = val
	}
	if val, err := db.GetSetting("api_keys.openai"); err == nil {
		c.APIKeys.OpenAI = val
	}
	if val, err := db.GetSetting("api_keys.anthropic"); err == nil {
		c.APIKeys.Anthropic = val
	}
	if val, err := db.GetSetting("api_keys.musicbrainz"); err == nil {
		c.APIKeys.MusicBrainz = val
	}
	if val, err := db.GetSetting("api_keys.mal_client_id"); err == nil {
		c.APIKeys.MALClientID = val
	}
	if val, err := db.GetSetting("api_keys.mal_client_secret"); err == nil {
		c.APIKeys.MALClientSecret = val
	}
	if val, err := db.GetSetting("api_keys.mal_redirect_url"); err == nil {
		c.APIKeys.MALRedirectURL = val
	}
	if val, err := db.GetSetting("server.port"); err == nil {
		c.Server.Port = val
	}
	if val, err := db.GetSetting("server.admin_key"); err == nil {
		c.Server.AdminKey = val
	}
	return nil
}

func (c *Config) SaveToDB(db DBProvider) error {
	db.SetSetting("api_keys.tmdb", c.APIKeys.TMDB)
	db.SetSetting("api_keys.openai", c.APIKeys.OpenAI)
	db.SetSetting("api_keys.anthropic", c.APIKeys.Anthropic)
	db.SetSetting("api_keys.musicbrainz", c.APIKeys.MusicBrainz)
	db.SetSetting("api_keys.mal_client_id", c.APIKeys.MALClientID)
	db.SetSetting("api_keys.mal_client_secret", c.APIKeys.MALClientSecret)
	db.SetSetting("api_keys.mal_redirect_url", c.APIKeys.MALRedirectURL)
	db.SetSetting("server.port", c.Server.Port)
	db.SetSetting("server.admin_key", c.Server.AdminKey)
	return nil
}
