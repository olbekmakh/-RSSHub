package db

import (
	"database/sql"
	"fmt"
	"time"


)

type DB struct {
	*sql.DB
}

func New(dsn string) (*DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	// reasonable ping
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return &DB{DB: db}, nil
}

// Feed and Article CRUD helpers (examples)
type Feed struct {
	ID        string
	Name      string
	URL       string
	CreatedAt time.Time
	UpdatedAt sql.NullTime
}

func (db *DB) AddFeed(name, url string) error {
	_, err := db.Exec("INSERT INTO feeds (name, url) VALUES ($1, $2)", name, url)
	return err
}

func (db *DB) DeleteFeedByName(name string) error {
	_, err := db.Exec("DELETE FROM feeds WHERE name = $1", name)
	return err
}

func (db *DB) ListFeeds(limit int) ([]Feed, error) {
	q := "SELECT id, name, url, created_at, updated_at FROM feeds ORDER BY created_at DESC"
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Feed
	for rows.Next() {
		var f Feed
		if err := rows.Scan(&f.ID, &f.Name, &f.URL, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

// SaveArticle with deduplication using UNIQUE(feed_id, link)
func (db *DB) SaveArticle(feedID, title, link, description string, publishedAt *time.Time) error {
	_, err := db.Exec(
		`INSERT INTO articles (feed_id, title, link, description, published_at) 
		 VALUES ($1,$2,$3,$4,$5) ON CONFLICT (feed_id, link) DO NOTHING`,
		feedID, title, link, description, publishedAt,
	)
	return err
}

// Get oldest N feeds (by updated_at nulls first)
func (db *DB) GetOldestFeeds(n int) ([]Feed, error) {
	rows, err := db.Query(`
		SELECT id, name, url, created_at, updated_at
		FROM feeds
		ORDER BY COALESCE(updated_at, to_timestamp(0)) ASC
		LIMIT $1`, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Feed
	for rows.Next() {
		var f Feed
		if err := rows.Scan(&f.ID, &f.Name, &f.URL, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

// Update feed updated_at
func (db *DB) TouchFeedUpdatedAt(feedID string) error {
	_, err := db.Exec("UPDATE feeds SET updated_at = now() WHERE id = $1", feedID)
	return err
}
