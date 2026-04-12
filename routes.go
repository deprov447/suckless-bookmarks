package main

import (
	"errors"
	"net/http"
)

type bookmarkRoute struct {
	GET    http.HandlerFunc
	POST   http.HandlerFunc
	DELETE http.HandlerFunc
}

func (rt bookmarkRoute) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if rt.GET != nil {
			rt.GET(w, r)
			return
		}
	case http.MethodPost:
		if rt.POST != nil {
			rt.POST(w, r)
			return
		}
	case http.MethodDelete:
		if rt.DELETE != nil {
			rt.DELETE(w, r)
			return
		}
	}
	writeError(w, 405, errors.New("method not allowed"))
}
