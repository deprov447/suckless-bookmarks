package bookmarks

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

type Store struct {
	db *sql.DB
}

func NewSQLiteStore(dbFile string) (*Store, error) {
	createDB := `
	CREATE TABLE IF NOT EXISTS bookmarks (
		id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		title TEXT NOT NULL,
		url TEXT NOT NULL
	);`

	db, err := sql.Open("sqlite3", dbFile+"?_journal_mode=WAL")
	if err != nil {
		return nil, err
	}

	if _, err := db.Exec(createDB); err != nil {
		db.Close()
		return nil, err
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) FindAll(limit, offset string) ([]Bookmark, error) {
	rows, err := s.db.Query(`
		SELECT *
		FROM bookmarks
		ORDER BY created_at DESC
		LIMIT ?
		OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []Bookmark
	for rows.Next() {
		var item Bookmark
		if err := rows.Scan(&item.ID, &item.CreatedAt, &item.Title, &item.URL); err != nil {
			return nil, err
		}
		data = append(data, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return data, nil
}

func (s *Store) Insert(title, url string) (int, error) {
	res, err := s.db.Exec(`
		INSERT INTO bookmarks (title, url)
		VALUES (?, ?)
	`, title, url)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

func (s *Store) Delete(id string) (int, error) {
	res, err := s.db.Exec(`
		DELETE FROM bookmarks
		WHERE id = ?
	`, id)
	if err != nil {
		return 0, err
	}

	rowsDeleted, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return int(rowsDeleted), nil
}
