package cli

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"
	"rsshub/internal/app"
)

type CLI struct {
	feeds *app.FeedUseCase
	arts  *app.ArticleUseCase
	agg   *app.Aggregator
	ctx   context.Context
}

func NewCLI(ctx context.Context, f *app.FeedUseCase, a *app.ArticleUseCase, ag *app.Aggregator) *CLI {
	return &CLI{ctx: ctx, feeds: f, arts: a, agg: ag}
}

func (c *CLI) Run() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: rsshub <command>")
		return
	}
	cmd := os.Args[1]

	switch cmd {
	case "add":
		url := os.Args[2]
		c.feeds.Add(url)
	case "list":
		feeds, _ := c.feeds.List()
		for _, f := range feeds {
			fmt.Printf("[%d] %s (%s)\n", f.ID, f.URL, f.LastUpdate.Format(time.RFC822))
		}
	case "delete":
		c.feeds.Delete(os.Args[2])
	case "articles":
		if len(os.Args) == 3 {
			arts, _ := c.arts.ListByFeed(os.Args[2])
			for _, a := range arts {
				fmt.Println(a.Title, "-", a.Link)
			}
		} else {
			arts, _ := c.arts.List()
			for _, a := range arts {
				fmt.Println(a.Title, "-", a.Link)
			}
		}
	case "set-interval":
		dur, _ := time.ParseDuration(os.Args[2])
		c.agg.SetInterval(dur)
		fmt.Println("Interval updated:", dur)
	case "set-workers":
		n := os.Args[2]
		w := 0
		fmt.Sscanf(n, "%d", &w)
		c.agg.SetWorkers(w)
		fmt.Println("Worker count updated:", w)
	default:
		fmt.Println("Unknown command:", strings.Join(os.Args, " "))
	}
}
