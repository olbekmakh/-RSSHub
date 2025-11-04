package domain

import (
	"errors"
	"time"
)

var (
	ErrEmptyName = errors.New("feed name cannot be empty")
	ErrEmptyURL  = errors.New("feed URL cannot be empty")
	ErrNotFound  = errors.New("feed not found")
)

type Feed struct {
	ID        string
	Name      string
	URL       string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewFeed(name, url string) (*Feed, error) {
	feed := &Feed{
		Name:      name,
		URL:       url,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := feed.Validate(); err != nil {
		return nil, err
	}

	return feed, nil
}

func (f *Feed) Validate() error {
	if f.Name == "" {
		return ErrEmptyName
	}
	if f.URL == "" {
		return ErrEmptyURL
	}
	return nil
}

func (f *Feed) IsStale(threshold time.Duration) bool {
	return time.Since(f.UpdatedAt) > threshold
}

func (f *Feed) MarkAsUpdated() {
	f.UpdatedAt = time.Now()
}
