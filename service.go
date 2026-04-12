package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

func getBookmarks(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()
	limit := queryParams.Get("limit")
	if limit == "" {
		limit = "100"
	}
	offset := queryParams.Get("offset")
	if offset == "" {
		offset = "0"
	}

	bookmarks, err := findAllBookmarks(limit, offset)
	if err != nil {
		writeError(w, 500, err)
		return
	}
	writeJSON(w, 200, bookmarks)
}

func createBookmark(w http.ResponseWriter, r *http.Request) {
	var bookmark Bookmark

	err := json.NewDecoder(r.Body).Decode(&bookmark)
	if err != nil {
		writeError(w, 400, err)
		return
	}
	defer r.Body.Close()

	if _, err := insertOneBookmark(bookmark.Title, bookmark.Url); err != nil {
		writeError(w, 500, err)
		return
	}
	w.WriteHeader(201)
}

func deleteBookmark(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, 400, errors.New("No id in query params"))
		return
	}

	rowsDeleted, err := deleteOneBookmark(id)
	if err != nil {
		writeError(w, 500, err)
		return
	}

	if rowsDeleted == 0 {
		writeError(w, 404, err)
		return
	}
	w.WriteHeader(204)
}
