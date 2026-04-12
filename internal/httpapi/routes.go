package httpapi

import (
	"errors"
	"net/http"

	"bookmark-min/internal/bookmarks"
	"bookmark-min/internal/httpapi/respond"
)

type methodRoute struct {
	get    http.HandlerFunc
	post   http.HandlerFunc
	delete http.HandlerFunc
}

func (rt methodRoute) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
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
		get:    handler.GetBookmarks,
		post:   handler.CreateBookmark,
		delete: handler.DeleteBookmark,
	})
}
