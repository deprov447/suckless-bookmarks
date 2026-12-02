# suckless-bookmarks (`bookmark-min`)

A single-binary, zero-JavaScript-framework bookmark manager and homelab launchpad written in Go. Designed for low-resource hardware (~5 MB RSS on a Raspberry Pi Zero 2 W).

## Features

- **Single static binary:** HTML, CSS, and JS are embedded at compile time (`//go:embed`) and inlined into a single document (~2.8 KB gzipped, zero external requests, no fonts or icons).
- **Pure-Go SQLite:** Uses `modernc.org/sqlite` (`CGO_ENABLED=0`) in WAL mode (`PRAGMA synchronous=NORMAL`) for simple cross-compilation and low-latency reads.
- **In-memory cache with ETags:** The full bookmark list is pre-serialized in memory with a SHA-256 ETag and only invalidated on write (`POST`, `PATCH`, `DELETE`).
- **Homelab sidebar + custom bookmarks:** Two-column CSS Grid layout with a static service sidebar (collapses into a `<details>` disclosure below `900px`) alongside your dynamic Pinned and All bookmark lists.
- **System theme:** Automatic light/dark mode via `@media (prefers-color-scheme: dark)`.

## Project Structure
```text
cmd/server/main.go               # HTTP server entrypoint (listens on :5000)
internal/bookmarks/
  ├── bookmark.go                # Bookmark model
  └── sqlite_store.go            # SQLite WAL store + in-memory JSON/ETag cache
internal/httpapi/
  ├── bookmark_handler.go        # REST handlers (GET, POST, PATCH, DELETE)
  ├── routes.go                  # Route registration + CORS middleware
  └── respond/respond.go         # JSON response helpers
internal/web/
  ├── site.go                    # Build-time CSS/JS inlining + ETag static handler
  └── static/
      ├── index.html             # Layout + static homelab service sidebar
      ├── styles.css             # Responsive two-column grid + light/dark theme
      └── script.js              # Bookmark CRUD + pin/unpin logic
release.sh                       # Minify, cross-compile (linux/arm64), deploy via SSH
```

## Build & Run

### Local Development
```
bash
go run ./cmd/server
```
The server listens on `http://localhost:5000` and creates `bookmarks.db` in the working directory.

### Cross-Compile for Raspberry Pi (`linux/arm64`)
```
bash
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags='-s -w' -o bookmark-min-server ./cmd/server
```

### Deploy

`release.sh` minifies the static assets (requires `minify`), cross-compiles the `arm64` binary, copies it to `/opt/bookmark-min` on the target host, and restarts `bookmark-min.service`:

```bash
./release.sh
```
## HTTP API

| Method | Path | Description |
| :--- | :--- | :--- |
| `GET` | `/` | Embedded web UI (`Cache-Control: public, max-age=86400`, `ETag`) |
| `GET` | `/bookmark` | List all bookmarks (pinned first, then newest; supports `If-None-Match`, `?limit=`, `?offset=`) |
| `POST` | `/bookmark` | Create a bookmark (`{"title": "Example", "url": "https://example.com"}`) |
| `PATCH` | `/bookmark` | Pin or unpin a bookmark (`{"id": "1", "pinned": true}`) |
 (2/3)
| `DELETE` | `/bookmark?id=<id>` | Delete a bookmark by ID |

## Customizing the Sidebar

Homelab service links live directly in `internal/web/static/index.html` inside `<nav class="sidebar">`. Edit the `<div class="navGroup">` blocks and rebuild the binary.
