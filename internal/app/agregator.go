package app

import (
	"context"
	"log"
	"sync"
	"time"
	"rsshub/internal/adapter/rss"
	"rsshub/internal/domain"
)

type Aggregator struct {
	feeds    domain.FeedRepository
	articles domain.ArticleRepository
	interval time.Duration
	workers  int
	mu       sync.Mutex
	cancel   context.CancelFunc
}

func NewAggregator(f domain.FeedRepository, a domain.ArticleRepository, interval time.Duration, workers int) *Aggregator {
	return &Aggregator{feeds: f, articles: a, interval: interval, workers: workers}
}

func (ag *Aggregator) Start(ctx context.Context) {
	ag.stopCurrent()
	ctx, cancel := context.WithCancel(ctx)
	ag.cancel = cancel

	ticker := time.NewTicker(ag.interval)
	jobs := make(chan domain.Feed, ag.workers)

	for i := 0; i < ag.workers; i++ {
		go ag.worker(ctx, jobs)
	}

	go func() {
		for {
			select {
			case <-ticker.C:
				feeds, _ := ag.feeds.GetOldestFeeds(ag.workers)
				for _, f := range feeds {
					jobs <- f
				}
			case <-ctx.Done():
				ticker.Stop()
				close(jobs)
				return
			}
		}
	}()
}

func (ag *Aggregator) worker(ctx context.Context, jobs <-chan domain.Feed) {
	for {
		select {
		case <-ctx.Done():
			return
		case feed, ok := <-jobs:
			if !ok {
				return
			}
			title, articles, err := rss.ParseFeed(feed.URL)
			if err != nil {
				log.Println("error parsing feed:", err)
				continue
			}
			ag.articles.SaveArticles(feed.ID, articles)
			ag.feeds.UpdateFeedTime(feed.ID, time.Now())
			log.Printf("Updated feed: %s (%d articles)\n", title, len(articles))
		}
	}
}

func (ag *Aggregator) stopCurrent() {
	ag.mu.Lock()
	defer ag.mu.Unlock()
	if ag.cancel != nil {
		ag.cancel()
	}
}

func (ag *Aggregator) SetInterval(d time.Duration) {
	ag.interval = d
}

func (ag *Aggregator) SetWorkers(n int) {
	ag.workers = n
}
