package main

import (
	"fmt"
	"log"
	"net/http"

	"bookmark-min/internal/bookmarks"
	"bookmark-min/internal/httpapi"
)

func main() {
	store, err := bookmarks.NewSQLiteStore("bookmarks.db")
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	mux := http.NewServeMux()
	httpapi.RegisterRoutes(mux, store)
	mux.Handle("/", http.FileServer(http.Dir("./static")))

	port := ":5000"
	fmt.Println("Server is running on port" + port)

	log.Fatal(http.ListenAndServe(port, mux))
}
