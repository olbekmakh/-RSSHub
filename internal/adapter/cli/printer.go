package cli

import (
	"fmt"

	"rsshub/internal/domain"
)

func PrintHelp() {
	fmt.Println(`
  Usage:
    rsshub COMMAND [OPTIONS]

  Common Commands:
       add             add new RSS feed
       set-interval    set RSS fetch interval
       set-workers     set number of workers
       list            list available RSS feeds
       delete          delete RSS feed
       articles        show latest articles
       fetch           starts the background process that periodically fetches and processes RSS feeds using a worker pool
`)
}

func PrintFeeds(feeds []*domain.Feed) {
	if len(feeds) == 0 {
		fmt.Println("No feeds found")
		return
	}

	fmt.Println("\n# Available RSS Feeds\n")
	for i, feed := range feeds {
		fmt.Printf("%d. Name: %s\n", i+1, feed.Name)
		fmt.Printf("   URL: %s\n", feed.URL)
		fmt.Printf("   Added: %s\n\n", feed.CreatedAt.Format("2006-01-02 15:04"))
	}
}

func PrintArticles(feedName string, articles []*domain.Article) {
	if len(articles) == 0 {
		fmt.Printf("No articles found for feed '%s'\n", feedName)
		return
	}

	fmt.Printf("\nFeed: %s\n\n", feedName)
	for i, article := range articles {
		fmt.Printf("%d. [%s] %s\n", i+1, article.PublishedAt.Format("2006-01-02"), article.Title)
		fmt.Printf("   %s\n\n", article.Link)
	}
}
