package usecase

import (
	"context"

	"rsshub/internal/domain"
)

type ArticleUseCase struct {
	articleRepo domain.ArticleRepository
}

func NewArticleUseCase(articleRepo domain.ArticleRepository) *ArticleUseCase {
	return &ArticleUseCase{
		articleRepo: articleRepo,
	}
}

func (uc *ArticleUseCase) GetArticlesByFeedName(ctx context.Context, feedName string, limit int) ([]*domain.Article, error) {
	if limit <= 0 {
		limit = 3
	}
	return uc.articleRepo.GetByFeedName(ctx, feedName, limit)
}

func (uc *ArticleUseCase) SaveArticle(ctx context.Context, article *domain.Article) error {
	exists, err := uc.articleRepo.Exists(ctx, article.Link)
	if err != nil {
		return err
	}

	if exists {
		return nil
	}

	return uc.articleRepo.Create(ctx, article)
}
