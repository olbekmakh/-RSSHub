package aggregator

import (
	"context"
	"fmt"
	"time"
)

type Aggregator struct {
	workers  int
	interval time.Duration
}

func New(workers int, interval time.Duration) *Aggregator {
	return &Aggregator{workers: workers, interval: interval}
}

func (a *Aggregator) Start(ctx context.Context) error {
	fmt.Printf("Aggregator started with %d workers, interval %v\n", a.workers, a.interval)
	<-ctx.Done()
	fmt.Println("Aggregator stopped gracefully")
	return nil
}
