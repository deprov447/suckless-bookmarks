package httpapi

import (
	"errors"
	"net/http"

	"bookmark-min/internal/bookmarks"
	"bookmark-min/internal/httpapi/respond"
)

type methodRoute struct {
	options http.HandlerFunc
	get     http.HandlerFunc
	post    http.HandlerFunc
	patch   http.HandlerFunc
	delete  http.HandlerFunc
}

func (rt methodRoute) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	allowBookmarkCORS(w)

	switch r.Method {
	case http.MethodOptions:
		if rt.options != nil {
			rt.options(w, r)
			return
		}
	case http.MethodGet:
		if rt.get != nil {
			rt.get(w, r)
			return
		}
	case http.MethodPost:
		if rt.post != nil {
			rt.post(w, r)
			return
		}
	case http.MethodPatch:
		if rt.patch != nil {
			rt.patch(w, r)
			return
		}
	case http.MethodDelete:
		if rt.delete != nil {
			rt.delete(w, r)
			return
		}
	}

	respond.Error(w, http.StatusMethodNotAllowed, errors.New("method not allowed"))
}

func RegisterRoutes(mux *http.ServeMux, store *bookmarks.Store) {
	handler := NewBookmarkHandler(store)
	mux.Handle("/bookmark", methodRoute{
		options: handler.OptionsBookmark,
		get:     handler.GetBookmarks,
		post:    handler.CreateBookmark,
		patch:   handler.PatchBookmark,
		delete:  handler.DeleteBookmark,
	})
}

func allowBookmarkCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, PATCH, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Max-Age", "86400")
}
