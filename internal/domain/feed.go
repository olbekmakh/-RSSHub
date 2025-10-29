package domain

import "time"

type Feed struct {
	ID         int
	URL        string
	Title      string
	LastUpdate time.Time
}

type FeedRepository interface {
	AddFeed(url string) error
	DeleteFeed(url string) error
	ListFeeds() ([]Feed, error)
	GetOldestFeeds(limit int) ([]Feed, error)
	UpdateFeedTime(id int, t time.Time) error
}
