package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"bookmark-min/internal/bookmarks"
	"bookmark-min/internal/httpapi/respond"
)

type BookmarkHandler struct {
	store *bookmarks.Store
}

func NewBookmarkHandler(store *bookmarks.Store) *BookmarkHandler {
	return &BookmarkHandler{store: store}
}

func (h *BookmarkHandler) GetBookmarks(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()
	limit := queryParams.Get("limit")
	if limit == "" {
		limit = "100"
	}
	offset := queryParams.Get("offset")
	if offset == "" {
		offset = "0"
	}

	items, err := h.store.FindAll(limit, offset)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err)
		return
	}

	respond.JSON(w, http.StatusOK, items)
}

func (h *BookmarkHandler) CreateBookmark(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var bookmark bookmarks.Bookmark
	if err := json.NewDecoder(r.Body).Decode(&bookmark); err != nil {
		respond.Error(w, http.StatusBadRequest, err)
		return
	}

	if _, err := h.store.Insert(bookmark.Title, bookmark.URL); err != nil {
		respond.Error(w, http.StatusInternalServerError, err)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *BookmarkHandler) DeleteBookmark(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		respond.Error(w, http.StatusBadRequest, errors.New("no id in query params"))
		return
	}

	rowsDeleted, err := h.store.Delete(id)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err)
		return
	}

	if rowsDeleted == 0 {
		respond.Error(w, http.StatusNotFound, errors.New("bookmark not found"))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
