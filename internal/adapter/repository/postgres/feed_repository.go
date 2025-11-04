package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"rsshub/internal/domain"
)

type FeedRepository struct {
	db *sql.DB
}

func NewFeedRepository(db *sql.DB) *FeedRepository {
	return &FeedRepository{db: db}
}

func (r *FeedRepository) Create(ctx context.Context, feed *domain.Feed) error {
	query := `
		INSERT INTO feeds (id, created_at, updated_at, name, url)
		VALUES (gen_random_uuid(), $1, $1, $2, $3)
		RETURNING id
	`
	err := r.db.QueryRowContext(ctx, query, time.Now(), feed.Name, feed.URL).Scan(&feed.ID)
	if err != nil {
		return fmt.Errorf("failed to create feed: %w", err)
	}
	return nil
}

func (r *FeedRepository) GetByID(ctx context.Context, id string) (*domain.Feed, error) {
	query := `
		SELECT id, created_at, updated_at, name, url
		FROM feeds
		WHERE id = $1
	`
	feed := &domain.Feed{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&feed.ID, &feed.CreatedAt, &feed.UpdatedAt, &feed.Name, &feed.URL,
	)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get feed by ID: %w", err)
	}
	return feed, nil
}

func (r *FeedRepository) GetByName(ctx context.Context, name string) (*domain.Feed, error) {
	query := `
		SELECT id, created_at, updated_at, name, url
		FROM feeds
		WHERE name = $1
	`
	feed := &domain.Feed{}
	err := r.db.QueryRowContext(ctx, query, name).Scan(
		&feed.ID, &feed.CreatedAt, &feed.UpdatedAt, &feed.Name, &feed.URL,
	)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get feed by name: %w", err)
	}
	return feed, nil
}

func (r *FeedRepository) GetOldest(ctx context.Context, limit int) ([]*domain.Feed, error) {
	query := `
		SELECT id, created_at, updated_at, name, url
		FROM feeds
		ORDER BY updated_at ASC, created_at ASC
		LIMIT $1
	`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get oldest feeds: %w", err)
	}
	defer rows.Close()

	var feeds []*domain.Feed
	for rows.Next() {
		feed := &domain.Feed{}
		if err := rows.Scan(&feed.ID, &feed.CreatedAt, &feed.UpdatedAt, &feed.Name, &feed.URL); err != nil {
			return nil, fmt.Errorf("failed to scan feed: %w", err)
		}
		feeds = append(feeds, feed)
	}

	return feeds, nil
}

func (r *FeedRepository) List(ctx context.Context, limit int) ([]*domain.Feed, error) {
	query := `
		SELECT id, created_at, updated_at, name, url
		FROM feeds
		ORDER BY created_at DESC
	`

	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
	}

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list feeds: %w", err)
	}
	defer rows.Close()

	var feeds []*domain.Feed
	for rows.Next() {
		feed := &domain.Feed{}
		if err := rows.Scan(&feed.ID, &feed.CreatedAt, &feed.UpdatedAt, &feed.Name, &feed.URL); err != nil {
			return nil, fmt.Errorf("failed to scan feed: %w", err)
		}
		feeds = append(feeds, feed)
	}

	return feeds, nil
}

func (r *FeedRepository) Update(ctx context.Context, feed *domain.Feed) error {
	query := `
		UPDATE feeds
		SET updated_at = $1, name = $2, url = $3
		WHERE id = $4
	`
	_, err := r.db.ExecContext(ctx, query, feed.UpdatedAt, feed.Name, feed.URL, feed.ID)
	if err != nil {
		return fmt.Errorf("failed to update feed: %w", err)
	}
	return nil
}

func (r *FeedRepository) Delete(ctx context.Context, name string) error {
	query := `DELETE FROM feeds WHERE name = $1`
	result, err := r.db.ExecContext(ctx, query, name)
	if err != nil {
		return fmt.Errorf("failed to delete feed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrNotFound
	}

	return nil
}
