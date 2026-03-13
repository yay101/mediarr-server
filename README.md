# mediarr-server

A media metadata server that provides a unified API for retrieving metadata from various public sources including TMDB, OpenLibrary, MusicBrainz, and MyAnimeList.

## Features

- Unified API for movies, TV shows, books, music, and manga metadata
- SQLite database for caching and storage
- AI-powered metadata deduplication and quality control
- Support for multiple public APIs
- Rate limiting and caching to respect external API limits
- RESTful API with JSON responses
- Configuration via YAML files and environment variables

## Prerequisites

- Go 1.24 or later
- SQLite3 development libraries

## Installation

1. Clone the repository
2. Install dependencies: `go mod tidy`
3. Configure the application by editing `config/config.yaml` or setting environment variables
4. Run the server: `go run main.go`

## Configuration

The application can be configured via environment variables or config file:

### Environment Variables

- `PORT` - Server port (default: 8080)
- `TMDB_API_KEY` - TMDB API key for movies/TV
- `OPENAI_API_KEY` - OpenAI API key for AI features
- `ANTHROPIC_API_KEY` - Anthropic API key for AI features
- `LOCAL_LLM_ENDPOINT` - Local LLM endpoint (default: http://localhost:11434/api/generate)
- `DATABASE_PATH` - Path to SQLite database (default: ./mediarr.db)

### Config File

Edit `config/config.yaml` for additional configuration options.

## API Endpoints

### Health Check
- `GET /health` - Returns server health status

### Media Management
- `GET /media` - List all media items (supports `type` and `limit` query params)
- `GET /media/:id` - Get a specific media item by ID
- `POST /media` - Create a new media item
- `PUT /media/:id` - Update an existing media item
- `DELETE /media/:id` - Delete a media item

### Search
- `GET /search?query={query}&type={type}` - Search for media across supported providers

### AI Operations
- `POST /ai/deduplicate` - Deduplicate media items using AI
- `POST /ai/analyze` - Analyze metadata using AI

## Supported APIs

- **TMDB** (The Movie Database) - Movies and TV shows
- **OpenLibrary** - Books
- **MusicBrainz** - Music
- **MyAnimeList** (via Jikan API) - Manga and anime

## AI Integration

The server supports AI-powered metadata deduplication and quality control using:
- OpenAI GPT models
- Anthropic Claude models
- Local LLM (Ollama, etc.)

## Example Usage

```bash
# Start the server
go run main.go

# Search for a movie
curl "http://localhost:8080/search?query=inception&type=movie"

# Search for a book
curl "http://localhost:8080/search?query=harry%20potter&type=book"

# List all media items
curl "http://localhost:8080/media"

# Create a new media item
curl -X POST "http://localhost:8080/media" \
  -H "Content-Type: application/json" \
  -d '{"title": "Test Movie", "media_type": "movie", "year": 2024}'
```

## License

This project is licensed under the MIT License.