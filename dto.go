package main

type Bookmark struct {
	Id        string `json:"id"`
	CreatedAt string `json:"created_at"`
	Title     string `json:"title"`
	Url       string `json:"url"`
}

func findAllBookmarks(limit, offset string) ([]Bookmark, error) {
	rows, err := db.Query(`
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

	data := []Bookmark{}
	for rows.Next() {
		i := Bookmark{}
		err = rows.Scan(&i.Id, &i.CreatedAt, &i.Title, &i.Url)
		if err != nil {
			return nil, err
		}
		data = append(data, i)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return data, nil
}

func insertOneBookmark(title, url string) (int, error) {
	res, err := db.Exec(`
		INSERT INTO bookmarks (title, url)
		VALUES (?,?)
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

func deleteOneBookmark(id string) (int, error) {
	res, err := db.Exec(`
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
