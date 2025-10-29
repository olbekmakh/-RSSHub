package domain

import "time"

type Article struct {
	ID       int
	FeedID   int
	Title    string
	Link     string
	PubDate  time.Time
	Content  string
}

type ArticleRepository interface {
	SaveArticles(feedID int, articles []Article) error
	ListArticles() ([]Article, error)
	ListByFeed(feedTitle string) ([]Article, error)
}
