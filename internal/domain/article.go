package domain

import (
	"errors"
	"time"
)

var (
	ErrEmptyTitle = errors.New("article title cannot be empty")
	ErrEmptyLink  = errors.New("article link cannot be empty")
)

type Article struct {
	ID          string
	Title       string
	Link        string
	Description string
	PublishedAt time.Time
	FeedID      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewArticle(title, link, description string, publishedAt time.Time, feedID string) (*Article, error) {
	article := &Article{
		Title:       title,
		Link:        link,
		Description: description,
		PublishedAt: publishedAt,
		FeedID:      feedID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := article.Validate(); err != nil {
		return nil, err
	}

	return article, nil
}

func (a *Article) Validate() error {
	if a.Title == "" {
		return ErrEmptyTitle
	}
	if a.Link == "" {
		return ErrEmptyLink
	}
	return nil
}

func (a *Article) IsSameAs(other *Article) bool {
	return a.Link == other.Link
}
