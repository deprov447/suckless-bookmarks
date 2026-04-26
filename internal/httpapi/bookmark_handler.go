package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"bookmark-min/internal/bookmarks"
	"bookmark-min/internal/httpapi/respond"
)

type BookmarkHandler struct {
	store *bookmarks.Store
}

func NewBookmarkHandler(store *bookmarks.Store) *BookmarkHandler {
	return &BookmarkHandler{store: store}
}

func (h *BookmarkHandler) OptionsBookmark(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (h *BookmarkHandler) GetBookmarks(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()
	limit := 100
	if raw := queryParams.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			respond.Error(w, http.StatusBadRequest, errors.New("invalid limit"))
			return
		}
		limit = parsed
	}

	offset := 0
	if raw := queryParams.Get("offset"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			respond.Error(w, http.StatusBadRequest, errors.New("invalid offset"))
			return
		}
		offset = parsed
	}

	payload, etag, err := h.store.ListJSON(limit, offset)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err)
		return
	}

	respond.JSONBytes(w, r, http.StatusOK, payload, etag)
}

func (h *BookmarkHandler) CreateBookmark(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var bookmark bookmarks.Bookmark
	if err := json.NewDecoder(r.Body).Decode(&bookmark); err != nil {
		respond.Error(w, http.StatusBadRequest, err)
		return
	}

	created, err := h.store.Insert(bookmark.Title, bookmark.URL)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err)
		return
	}

	respond.JSON(w, http.StatusCreated, created)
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

func (h *BookmarkHandler) PatchBookmark(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var payload struct {
		ID     string `json:"id"`
		Pinned bool   `json:"pinned"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		respond.Error(w, http.StatusBadRequest, err)
		return
	}

	if payload.ID == "" {
		respond.Error(w, http.StatusBadRequest, errors.New("no id in request body"))
		return
	}

	if err := h.store.Pin(payload.ID, payload.Pinned); err != nil {
		respond.Error(w, http.StatusInternalServerError, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
