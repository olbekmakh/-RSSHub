package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"rsshub/internal/usecase"
)

var (
	globalAggregator atomic.Pointer[usecase.AggregatorUseCase]
	isRunning        atomic.Bool
)

type Handler struct {
	feedUC       *usecase.FeedUseCase
	articleUC    *usecase.ArticleUseCase
	aggregatorUC *usecase.AggregatorUseCase
}

func NewHandler(
	feedUC *usecase.FeedUseCase,
	articleUC *usecase.ArticleUseCase,
	aggregatorUC *usecase.AggregatorUseCase,
) *Handler {
	return &Handler{
		feedUC:       feedUC,
		articleUC:    articleUC,
		aggregatorUC: aggregatorUC,
	}
}

func (h *Handler) HandleAdd(name, url string) error {
	ctx := context.Background()
	if err := h.feedUC.AddFeed(ctx, name, url); err != nil {
		return err
	}
	fmt.Printf("Feed '%s' added successfully\n", name)
	return nil
}

func (h *Handler) HandleList(num int) error {
	ctx := context.Background()
	feeds, err := h.feedUC.ListFeeds(ctx, num)
	if err != nil {
		return err
	}

	PrintFeeds(feeds)
	return nil
}

func (h *Handler) HandleDelete(name string) error {
	ctx := context.Background()
	if err := h.feedUC.DeleteFeed(ctx, name); err != nil {
		return err
	}
	fmt.Printf("Feed '%s' deleted successfully\n", name)
	return nil
}

func (h *Handler) HandleArticles(feedName string, num int) error {
	ctx := context.Background()
	articles, err := h.articleUC.GetArticlesByFeedName(ctx, feedName, num)
	if err != nil {
		return err
	}

	PrintArticles(feedName, articles)
	return nil
}

func (h *Handler) HandleFetch() error {
	if !isRunning.CompareAndSwap(false, true) {
		fmt.Println("Background process is already running")
		return nil
	}
	defer isRunning.Store(false)

	globalAggregator.Store(h.aggregatorUC)

	interval := h.aggregatorUC.GetInterval()
	workers := h.aggregatorUC.GetWorkers()

	fmt.Printf("The background process for fetching feeds has started (interval = %d minutes, workers = %d)\n",
		int(interval.Minutes()), workers)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	errChan := make(chan error, 1)
	go func() {
		errChan <- h.aggregatorUC.Start(ctx)
	}()

	select {
	case <-sigChan:
		fmt.Println("\nGraceful shutdown: aggregator stopped")
		cancel()
		if err := h.aggregatorUC.Stop(); err != nil {
			return err
		}
	case err := <-errChan:
		if err != nil {
			return err
		}
	}

	return nil
}

func (h *Handler) HandleSetInterval(duration time.Duration) error {
	agg := globalAggregator.Load()
	if agg == nil {
		return fmt.Errorf("aggregator not running")
	}

	oldInterval := agg.GetInterval()
	agg.SetInterval(duration)

	fmt.Printf("Interval of fetching feeds changed from %d minutes to %d minutes\n",
		int(oldInterval.Minutes()), int(duration.Minutes()))
	return nil
}

func (h *Handler) HandleSetWorkers(count int) error {
	agg := globalAggregator.Load()
	if agg == nil {
		return fmt.Errorf("aggregator not running")
	}

	oldCount := agg.GetWorkers()
	if err := agg.Resize(count); err != nil {
		return err
	}

	fmt.Printf("Number of workers changed from %d to %d\n", oldCount, count)
	return nil
}
