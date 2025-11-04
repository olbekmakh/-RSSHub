package domain

import "context"

type FeedRepository interface {
	Create(ctx context.Context, feed *Feed) error
	GetByID(ctx context.Context, id string) (*Feed, error)
	GetByName(ctx context.Context, name string) (*Feed, error)
	GetOldest(ctx context.Context, limit int) ([]*Feed, error)
	List(ctx context.Context, limit int) ([]*Feed, error)
	Update(ctx context.Context, feed *Feed) error
	Delete(ctx context.Context, name string) error
}

type ArticleRepository interface {
	Create(ctx context.Context, article *Article) error
	GetByLink(ctx context.Context, link string) (*Article, error)
	GetByFeedName(ctx context.Context, feedName string, limit int) ([]*Article, error)
	Exists(ctx context.Context, link string) (bool, error)
}

type RSSParser interface {
	Fetch(ctx context.Context, url string) ([]*Article, error)
}
