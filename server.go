package main

import (
	"database/sql"
	"fmt"
	"net/http"
)

var db *sql.DB

func main() {
	dbFile := "bookmarks.db"
	var err error
	db, err = initDB(dbFile)
	if err != nil {
		fmt.Println(err)
	}

	http.Handle("/bookmark", bookmarkRoute{
		GET:    getBookmarks,
		POST:   createBookmark,
		DELETE: deleteBookmark,
	})

	http.Handle("/", http.FileServer(http.Dir("./static")))

	port := ":5000"
	fmt.Println("Server is running on port" + port)

	fmt.Println(http.ListenAndServe(port, nil))
}
