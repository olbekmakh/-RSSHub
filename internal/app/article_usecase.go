package app

import "rsshub/internal/domain"

type ArticleUseCase struct {
	repo domain.ArticleRepository
}

func NewArticleUseCase(r domain.ArticleRepository) *ArticleUseCase {
	return &ArticleUseCase{repo: r}
}

func (u *ArticleUseCase) List() ([]domain.Article, error) {
	return u.repo.ListArticles()
}

func (u *ArticleUseCase) ListByFeed(feed string) ([]domain.Article, error) {
	return u.repo.ListByFeed(feed)
}
