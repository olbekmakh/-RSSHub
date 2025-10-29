package app

import "rsshub/internal/domain"

type FeedUseCase struct {
	repo domain.FeedRepository
}

func NewFeedUseCase(r domain.FeedRepository) *FeedUseCase {
	return &FeedUseCase{repo: r}
}

func (u *FeedUseCase) Add(url string) error      { return u.repo.AddFeed(url) }
func (u *FeedUseCase) Delete(url string) error   { return u.repo.DeleteFeed(url) }
func (u *FeedUseCase) List() ([]domain.Feed, error) { return u.repo.ListFeeds() }
