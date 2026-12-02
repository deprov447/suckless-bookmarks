# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

A minimal bookmark management web service written in Go. Features:
- SQLite database with WAL mode for bookmark storage
- REST API with CORS support
- Simple web UI with embedded static assets
- In-memory caching with pre-computed JSON and ETags for performance

## Architecture

```
cmd/server/main.go          # Entry point, HTTP server setup
internal/bookmarks/         # Data layer
  - bookmark.go             # Bookmark struct
  - sqlite_store.go         # SQLite store with in-memory cache
internal/httpapi/           # HTTP handlers
  - bookmark_handler.go     # CRUD handlers
  - routes.go               # Route registration with CORS
  - respond/                # Response helpers
internal/web/               # Static web assets
  - site.go                 # Embedded HTML/CSS/JS
  - static/                 # Source files for web UI
    - index.html            # Layout + sidebar service links (static list)
    - styles.css            # Two-column grid, light/dark via prefers-color-scheme
    - script.js             # Bookmark list CRUD
```

### Key Design Patterns

**In-memory caching**: The `Store` maintains a cached copy of all bookmarks with pre-computed JSON and ETag. Cache is invalidated on insert/delete. This allows fast responses for the full bookmark list.

**Embedded static assets**: Web UI assets (HTML/CSS/JS) are embedded at build time using `//go:embed`. The `Site` struct inlines CSS/JS into the HTML for single-file delivery.

**SQLite with WAL**: Database uses Write-Ahead Logging mode with `PRAGMA synchronous=NORMAL` for better concurrency while maintaining durability.

## Common Commands

### Development
```bash
# Run the server
go run ./cmd/server

# Build binary
go build ./cmd/server

# Build for Linux ARM64 (for deployment)
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags='-s -w' -o bookmark-min-server ./cmd/server
```

### Deployment
```bash
# Release script builds and deploys to remote server
./release.sh
```

## API Endpoints

- `GET /bookmark?limit=100&offset=0` - List bookmarks (JSON array with ETag)
- `POST /bookmark` - Create bookmark (JSON body: `{"title": "...", "url": "..."}`)
- `DELETE /bookmark?id=<id>` - Delete bookmark
- `GET /` - Web UI

## Database

SQLite database file: `bookmarks.db`

Schema:
```sql
CREATE TABLE bookmarks (
    id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    title TEXT NOT NULL,
    url TEXT NOT NULL
);
```

## Notes

- Server runs on port 5000 by default
- CORS is enabled for all origins
- No authentication - intended for personal use
- Static assets are cached for 24 hours with ETag support
