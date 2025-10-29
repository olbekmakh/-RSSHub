package storage

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
	"rsshub/internal/domain"
)

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(host, port, user, password, dbname string) *PostgresStorage {
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	return &PostgresStorage{db: db}
}

func (s *PostgresStorage) AddFeed(url string) error {
	_, err := s.db.Exec("INSERT INTO feeds (url, last_update) VALUES ($1, NOW()) ON CONFLICT DO NOTHING", url)
	return err
}

func (s *PostgresStorage) DeleteFeed(url string) error {
	_, err := s.db.Exec("DELETE FROM feeds WHERE url=$1", url)
	return err
}

func (s *PostgresStorage) ListFeeds() ([]domain.Feed, error) {
	rows, err := s.db.Query("SELECT id, url, title, last_update FROM feeds ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var feeds []domain.Feed
	for rows.Next() {
		var f domain.Feed
		rows.Scan(&f.ID, &f.URL, &f.Title, &f.LastUpdate)
		feeds = append(feeds, f)
	}
	return feeds, nil
}

func (s *PostgresStorage) GetOldestFeeds(limit int) ([]domain.Feed, error) {
	rows, err := s.db.Query("SELECT id, url, title, last_update FROM feeds ORDER BY last_update ASC LIMIT $1", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var feeds []domain.Feed
	for rows.Next() {
		var f domain.Feed
		rows.Scan(&f.ID, &f.URL, &f.Title, &f.LastUpdate)
		feeds = append(feeds, f)
	}
	return feeds, nil
}

func (s *PostgresStorage) UpdateFeedTime(id int, t time.Time) error {
	_, err := s.db.Exec("UPDATE feeds SET last_update=$1 WHERE id=$2", t, id)
	return err
}

func (s *PostgresStorage) SaveArticles(feedID int, articles []domain.Article) error {
	for _, a := range articles {
		_, _ = s.db.Exec(`
			INSERT INTO articles (feed_id, title, link, pub_date, content)
			VALUES ($1,$2,$3,$4,$5)
			ON CONFLICT (link) DO NOTHING`,
			feedID, a.Title, a.Link, a.PubDate, a.Content)
	}
	return nil
}

func (s *PostgresStorage) ListArticles() ([]domain.Article, error) {
	rows, err := s.db.Query("SELECT id, feed_id, title, link, pub_date, content FROM articles ORDER BY pub_date DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []domain.Article
	for rows.Next() {
		var a domain.Article
		rows.Scan(&a.ID, &a.FeedID, &a.Title, &a.Link, &a.PubDate, &a.Content)
		articles = append(articles, a)
	}
	return articles, nil
}

func (s *PostgresStorage) ListByFeed(feedTitle string) ([]domain.Article, error) {
	rows, err := s.db.Query(`
		SELECT a.id, a.feed_id, a.title, a.link, a.pub_date, a.content
		FROM articles a
		JOIN feeds f ON a.feed_id=f.id
		WHERE f.title ILIKE $1
		ORDER BY a.pub_date DESC`, "%"+feedTitle+"%")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []domain.Article
	for rows.Next() {
		var a domain.Article
		rows.Scan(&a.ID, &a.FeedID, &a.Title, &a.Link, &a.PubDate, &a.Content)
		articles = append(articles, a)
	}
	return articles, nil
}
