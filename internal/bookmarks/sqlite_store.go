package bookmarks

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"sync"

	_ "modernc.org/sqlite"
)

type Store struct {
	db      *sql.DB
	mu      sync.RWMutex
	items   []Bookmark
	allJSON []byte
	allETag string
}

func NewSQLiteStore(dbFile string) (*Store, error) {
	createDB := `
	CREATE TABLE IF NOT EXISTS bookmarks (
		id INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		title TEXT NOT NULL,
		url TEXT NOT NULL,
		pinned BOOLEAN NOT NULL DEFAULT 0,
		pinned_at DATETIME
	);`

	db, err := sql.Open("sqlite", dbFile+"?_journal_mode=WAL")
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if _, err := db.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA synchronous=NORMAL;`); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA temp_store=MEMORY;`); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA busy_timeout=5000;`); err != nil {
		db.Close()
		return nil, err
	}

	if _, err := db.Exec(createDB); err != nil {
		db.Close()
		return nil, err
	}

	store := &Store{db: db}
	if err := store.reloadCache(); err != nil {
		db.Close()
		return nil, err
	}

	return store, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) reloadCache() error {
	items, err := s.loadAllFromDB()
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.items = items
	return s.refreshJSONLocked()
}

func (s *Store) loadAllFromDB() ([]Bookmark, error) {
	rows, err := s.db.Query(`
		SELECT id, created_at, title, url, pinned
		FROM bookmarks
		ORDER BY pinned_at DESC NULLS LAST, created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []Bookmark
	for rows.Next() {
		var item Bookmark
		if err := rows.Scan(&item.ID, &item.CreatedAt, &item.Title, &item.URL, &item.Pinned); err != nil {
			return nil, err
		}
		data = append(data, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return data, nil
}

func (s *Store) refreshJSONLocked() error {
	items := s.items
	if items == nil {
		items = []Bookmark{}
	}

	payload, err := json.Marshal(items)
	if err != nil {
		return err
	}

	sum := sha256.Sum256(payload)

	s.items = append([]Bookmark(nil), items...)
	s.allJSON = payload
	s.allETag = `"` + hex.EncodeToString(sum[:]) + `"`
	return nil
}

func (s *Store) ListJSON(limit, offset int) ([]byte, string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if offset > len(s.items) {
		return []byte("[]"), "", nil
	}

	end := offset + limit
	if end > len(s.items) {
		end = len(s.items)
	}

	if offset == 0 && end == len(s.items) {
		return append([]byte(nil), s.allJSON...), s.allETag, nil
	}

	payload, err := json.Marshal(s.items[offset:end])
	if err != nil {
		return nil, "", err
	}

	if payload == nil {
		payload = []byte("[]")
	}

	return payload, "", nil
}

func (s *Store) Insert(title, url string) (Bookmark, error) {
	res, err := s.db.Exec(`
		INSERT INTO bookmarks (title, url)
		VALUES (?, ?)
	`, title, url)
	if err != nil {
		return Bookmark{}, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return Bookmark{}, err
	}

	item, err := s.findByIDFromDB(id)
	if err != nil {
		if reloadErr := s.reloadCache(); reloadErr != nil {
			return Bookmark{}, reloadErr
		}
		return Bookmark{
			ID:    strconv.FormatInt(id, 10),
			Title: title,
			URL:   url,
		}, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.items = append([]Bookmark{item}, s.items...)
	if err := s.refreshJSONLocked(); err != nil {
		return Bookmark{}, err
	}

	return item, nil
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

	if rowsDeleted == 0 {
		return 0, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	next := s.items[:0]
	for _, item := range s.items {
		if item.ID != id {
			next = append(next, item)
		}
	}
	s.items = next
	if err := s.refreshJSONLocked(); err != nil {
		return 0, err
	}

	return int(rowsDeleted), nil
}

func (s *Store) Pin(id string, pinned bool) error {
	var err error
	if pinned {
		_, err = s.db.Exec(`
			UPDATE bookmarks
			SET pinned = 1, pinned_at = CURRENT_TIMESTAMP
			WHERE id = ?
		`, id)
	} else {
		_, err = s.db.Exec(`
			UPDATE bookmarks
			SET pinned = 0, pinned_at = NULL
			WHERE id = ?
		`, id)
	}
	if err != nil {
		return err
	}

	return s.reloadCache()
}

func (s *Store) findByIDFromDB(id int64) (Bookmark, error) {
	var item Bookmark
	err := s.db.QueryRow(`
		SELECT id, created_at, title, url, pinned
		FROM bookmarks
		WHERE id = ?
	`, id).Scan(&item.ID, &item.CreatedAt, &item.Title, &item.URL, &item.Pinned)
	return item, err
}
