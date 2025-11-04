package usecase

import (
	"context"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"rsshub/internal/domain"
)

type AggregatorUseCase struct {
	feedRepo    domain.FeedRepository
	articleRepo domain.ArticleRepository
	rssParser   domain.RSSParser

	interval atomic.Value
	workers  atomic.Int32

	ticker      *time.Ticker
	tickerMutex sync.Mutex

	jobsChan    chan *domain.Feed
	stopChan    chan struct{}
	workersDone sync.WaitGroup

	ctx    context.Context
	cancel context.CancelFunc
}

func NewAggregatorUseCase(
	feedRepo domain.FeedRepository,
	articleRepo domain.ArticleRepository,
	rssParser domain.RSSParser,
	interval time.Duration,
	workers int,
) *AggregatorUseCase {
	uc := &AggregatorUseCase{
		feedRepo:    feedRepo,
		articleRepo: articleRepo,
		rssParser:   rssParser,
		jobsChan:    make(chan *domain.Feed, workers*2),
		stopChan:    make(chan struct{}),
	}
	uc.interval.Store(interval)
	uc.workers.Store(int32(workers))
	return uc
}

func (uc *AggregatorUseCase) Start(ctx context.Context) error {
	uc.ctx, uc.cancel = context.WithCancel(ctx)
	defer uc.cancel()

	workersCount := int(uc.workers.Load())
	for i := 0; i < workersCount; i++ {
		uc.workersDone.Add(1)
		go uc.worker(i + 1)
	}

	interval := uc.interval.Load().(time.Duration)
	uc.tickerMutex.Lock()
	uc.ticker = time.NewTicker(interval)
	uc.tickerMutex.Unlock()

	uc.fetchFeeds()

	for {
		select {
		case <-uc.ctx.Done():
			return uc.shutdown()
		case <-uc.stopChan:
			return uc.shutdown()
		case <-uc.ticker.C:
			uc.fetchFeeds()
		}
	}
}

func (uc *AggregatorUseCase) Stop() error {
	close(uc.stopChan)
	return nil
}

func (uc *AggregatorUseCase) SetInterval(d time.Duration) {
	uc.tickerMutex.Lock()
	defer uc.tickerMutex.Unlock()

	if uc.ticker != nil {
		uc.ticker.Stop()
		uc.ticker = time.NewTicker(d)
	}
	uc.interval.Store(d)
}

func (uc *AggregatorUseCase) GetInterval() time.Duration {
	return uc.interval.Load().(time.Duration)
}

func (uc *AggregatorUseCase) Resize(workers int) error {
	oldWorkers := int(uc.workers.Load())
	uc.workers.Store(int32(workers))

	if workers > oldWorkers {
		for i := oldWorkers; i < workers; i++ {
			uc.workersDone.Add(1)
			go uc.worker(i + 1)
		}
	}

	return nil
}

func (uc *AggregatorUseCase) GetWorkers() int {
	return int(uc.workers.Load())
}

func (uc *AggregatorUseCase) fetchFeeds() {
	workers := int(uc.workers.Load())
	feeds, err := uc.feedRepo.GetOldest(uc.ctx, workers)
	if err != nil {
		log.Printf("Failed to get oldest feeds: %v", err)
		return
	}

	for _, feed := range feeds {
		select {
		case uc.jobsChan <- feed:
		case <-uc.ctx.Done():
			return
		}
	}
}

func (uc *AggregatorUseCase) worker(id int) {
	defer uc.workersDone.Done()

	for {
		select {
		case feed, ok := <-uc.jobsChan:
			if !ok {
				return
			}
			uc.processFeed(feed, id)
		case <-uc.ctx.Done():
			return
		}
	}
}

func (uc *AggregatorUseCase) processFeed(feed *domain.Feed, workerID int) {
	log.Printf("[Worker %d] Fetching feed: %s (%s)", workerID, feed.Name, feed.URL)

	articles, err := uc.rssParser.Fetch(uc.ctx, feed.URL)
	if err != nil {
		log.Printf("[Worker %d] Failed to fetch feed %s: %v", workerID, feed.Name, err)
		return
	}

	articlesCount := 0
	for _, article := range articles {
		article.FeedID = feed.ID

		exists, _ := uc.articleRepo.Exists(uc.ctx, article.Link)
		if exists {
			continue
		}

		if err := uc.articleRepo.Create(uc.ctx, article); err != nil {
			log.Printf("[Worker %d] Failed to save article: %v", workerID, err)
			continue
		}
		articlesCount++
	}

	feed.MarkAsUpdated()
	if err := uc.feedRepo.Update(uc.ctx, feed); err != nil {
		log.Printf("[Worker %d] Failed to update feed timestamp: %v", workerID, err)
	}

	log.Printf("[Worker %d] Processed feed %s: %d articles", workerID, feed.Name, articlesCount)
}

func (uc *AggregatorUseCase) shutdown() error {
	uc.tickerMutex.Lock()
	if uc.ticker != nil {
		uc.ticker.Stop()
	}
	uc.tickerMutex.Unlock()

	close(uc.jobsChan)
	uc.workersDone.Wait()

	return nil
}
