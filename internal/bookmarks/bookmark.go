package bookmarks

type Bookmark struct {
	ID        string `json:"id"`
	CreatedAt string `json:"created_at"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	Pinned    bool   `json:"pinned"`
}
