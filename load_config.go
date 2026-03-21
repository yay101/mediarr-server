package main

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"io/ioutil"
	"log"
	"mediarr-server/internal/database"
)

type Config struct {
	Server struct {
		Port     string `yaml:"port"`
		AdminKey string `yaml:"admin_key"`
	} `yaml:"server"`
	APIKeys struct {
		TMDB            string `yaml:"tmdb"`
		OpenLibrary     string `yaml:"openlibrary"`
		MusicBrainz     string `yaml:"musicbrainz"`
		MALClientID     string `yaml:"mal_client_id"`
		MALClientSecret string `yaml:"mal_client_secret"`
		MALRedirectURL  string `yaml:"mal_redirect_url"`
	} `yaml:"api_keys"`
}

func main() {
	data, err := ioutil.ReadFile("/home/dave/workspace/mediarr-server-config.yaml")
	if err != nil {
		log.Fatalf("failed to read config file: %v", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("failed to unmarshal yaml: %v", err)
	}

	db, err := database.NewDB("/home/dave/workspace/mediarr-server/mediarr.db")
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	if cfg.APIKeys.TMDB != "" {
		db.SetSetting("api_keys.tmdb", cfg.APIKeys.TMDB)
		fmt.Println("Loaded TMDB API Key")
	}
	if cfg.APIKeys.MALClientID != "" {
		db.SetSetting("api_keys.mal_client_id", cfg.APIKeys.MALClientID)
	}
	if cfg.APIKeys.MALClientSecret != "" {
		db.SetSetting("api_keys.mal_client_secret", cfg.APIKeys.MALClientSecret)
	}
	if cfg.APIKeys.MALRedirectURL != "" {
		db.SetSetting("api_keys.mal_redirect_url", cfg.APIKeys.MALRedirectURL)
	}
	if cfg.Server.Port != "" {
		db.SetSetting("server.port", cfg.Server.Port)
	}
	if cfg.Server.AdminKey != "" {
		db.SetSetting("server.admin_key", cfg.Server.AdminKey)
	}

	fmt.Println("Config loaded into database successfully.")
}
