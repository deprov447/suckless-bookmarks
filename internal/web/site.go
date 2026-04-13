package web

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"net/http"
	"strings"
)

//go:embed static/index.html static/script.js static/styles.css
var assets embed.FS

type Site struct {
	page        []byte
	etag        string
	faviconETag string
}

func NewSite() (*Site, error) {
	html, err := assets.ReadFile("static/index.html")
	if err != nil {
		return nil, err
	}

	css, err := assets.ReadFile("static/styles.css")
	if err != nil {
		return nil, err
	}

	js, err := assets.ReadFile("static/script.js")
	if err != nil {
		return nil, err
	}

	page := strings.Replace(string(html), "/*__INLINE_CSS__*/", string(css), 1)
	page = strings.Replace(page, "/*__INLINE_JS__*/", string(js), 1)

	sum := sha256.Sum256([]byte(page))

	return &Site{
		page:        []byte(page),
		etag:        `"` + hex.EncodeToString(sum[:]) + `"`,
		faviconETag: `"favicon-empty"`,
	}, nil
}

func (s *Site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/favicon.ico" {
		if r.Header.Get("If-None-Match") == s.faviconETag {
			w.WriteHeader(http.StatusNotModified)
			return
		}

		w.Header().Set("Cache-Control", "public, max-age=604800")
		w.Header().Set("ETag", s.faviconETag)
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if r.URL.Path != "/" && r.URL.Path != "/index.html" {
		http.NotFound(w, r)
		return
	}

	if r.Header.Get("If-None-Match") == s.etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("ETag", s.etag)
	w.Write(s.page)
}
