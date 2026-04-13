package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"bookmark-min/internal/bookmarks"
	"bookmark-min/internal/httpapi"
	"bookmark-min/internal/web"
)

func main() {
	store, err := bookmarks.NewSQLiteStore("bookmarks.db")
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	site, err := web.NewSite()
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	httpapi.RegisterRoutes(mux, store)
	mux.Handle("/", site)

	port := ":5000"
	fmt.Println("Server is running on port" + port)

	server := &http.Server{
		Addr:              port,
		Handler:           mux,
		ReadHeaderTimeout: 2 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	log.Fatal(server.ListenAndServe())
}
