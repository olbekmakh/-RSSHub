package usecase

import (
	"context"

	"rsshub/internal/domain"
)

type FeedUseCase struct {
	feedRepo domain.FeedRepository
}

func NewFeedUseCase(feedRepo domain.FeedRepository) *FeedUseCase {
	return &FeedUseCase{
		feedRepo: feedRepo,
	}
}

func (uc *FeedUseCase) AddFeed(ctx context.Context, name, url string) error {
	feed, err := domain.NewFeed(name, url)
	if err != nil {
		return err
	}

	return uc.feedRepo.Create(ctx, feed)
}

func (uc *FeedUseCase) ListFeeds(ctx context.Context, limit int) ([]*domain.Feed, error) {
	return uc.feedRepo.List(ctx, limit)
}

func (uc *FeedUseCase) DeleteFeed(ctx context.Context, name string) error {
	return uc.feedRepo.Delete(ctx, name)
}

func (uc *FeedUseCase) GetFeedByName(ctx context.Context, name string) (*domain.Feed, error) {
	return uc.feedRepo.GetByName(ctx, name)
}
