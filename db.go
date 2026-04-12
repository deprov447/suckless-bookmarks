package main

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

func initDB(dbFile string) (*sql.DB, error) {
	createDB := `
	CREATE TABLE IF NOT EXISTS bookmarks (
		id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
		created_at DATETIME  NOT NULL DEFAULT CURRENT_TIMESTAMP,
		title TEXT NOT NULL,
		url TEXT NOT NULL
	);`

	db, err := sql.Open("sqlite3", dbFile+"?_journal_mode=WAL")
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(createDB)
	if err != nil {
		return nil, err
	}

	return db, nil
}
