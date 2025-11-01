package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"rsshub/internal/domain"
)

type ArticleRepository struct {
	db *sql.DB
}

func NewArticleRepository(db *sql.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) Create(ctx context.Context, article *domain.Article) error {
	query := `
		INSERT INTO articles (id, created_at, updated_at, title, link, published_at, description, feed_id)
		VALUES (gen_random_uuid(), $1, $1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	err := r.db.QueryRowContext(ctx, query,
		article.CreatedAt,
		article.Title,
		article.Link,
		article.PublishedAt,
		article.Description,
		article.FeedID,
	).Scan(&article.ID)

	if err != nil {
		return fmt.Errorf("failed to create article: %w", err)
	}
	return nil
}

func (r *ArticleRepository) GetByLink(ctx context.Context, link string) (*domain.Article, error) {
	query := `
		SELECT id, created_at, updated_at, title, link, published_at, description, feed_id
		FROM articles
		WHERE link = $1
	`
	article := &domain.Article{}
	err := r.db.QueryRowContext(ctx, query, link).Scan(
		&article.ID,
		&article.CreatedAt,
		&article.UpdatedAt,
		&article.Title,
		&article.Link,
		&article.PublishedAt,
		&article.Description,
		&article.FeedID,
	)

	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get article by link: %w", err)
	}
	return article, nil
}

func (r *ArticleRepository) GetByFeedName(ctx context.Context, feedName string, limit int) ([]*domain.Article, error) {
	query := `
		SELECT a.id, a.created_at, a.updated_at, a.title, a.link, a.published_at, a.description, a.feed_id
		FROM articles a
		JOIN feeds f ON a.feed_id = f.id
		WHERE f.name = $1
		ORDER BY a.published_at DESC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, query, feedName, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get articles by feed name: %w", err)
	}
	defer rows.Close()

	var articles []*domain.Article
	for rows.Next() {
		article := &domain.Article{}
		if err := rows.Scan(
			&article.ID,
			&article.CreatedAt,
			&article.UpdatedAt,
			&article.Title,
			&article.Link,
			&article.PublishedAt,
			&article.Description,
			&article.FeedID,
		); err != nil {
			return nil, fmt.Errorf("failed to scan article: %w", err)
		}
		articles = append(articles, article)
	}

	return articles, nil
}

func (r *ArticleRepository) Exists(ctx context.Context, link string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM articles WHERE link = $1)`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, link).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check article existence: %w", err)
	}
	return exists, nil
}