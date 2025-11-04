package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"rsshub/internal/adapter/cli"
	"rsshub/internal/adapter/config"
	"rsshub/internal/adapter/repository/postgres"
	"rsshub/internal/adapter/rss"
	"rsshub/internal/usecase"
)

func main() {
	if len(os.Args) < 2 {
		cli.PrintHelp()
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := postgres.NewDatabase(cfg.Database.ConnectionString())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.RunMigrations(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	conn := db.GetConnection()
	feedRepo := postgres.NewFeedRepository(conn)
	articleRepo := postgres.NewArticleRepository(conn)
	rssParser := rss.NewParser()

	feedUC := usecase.NewFeedUseCase(feedRepo)
	articleUC := usecase.NewArticleUseCase(articleRepo)

	interval := time.Duration(cfg.Aggregator.IntervalMinutes) * time.Minute
	aggregatorUC := usecase.NewAggregatorUseCase(
		feedRepo,
		articleRepo,
		rssParser,
		interval,
		cfg.Aggregator.WorkersCount,
	)

	handler := cli.NewHandler(feedUC, articleUC, aggregatorUC)

	command := os.Args[1]

	switch command {
	case "add":
		handleAdd(handler)
	case "list":
		handleList(handler)
	case "delete":
		handleDelete(handler)
	case "articles":
		handleArticles(handler)
	case "fetch":
		handleFetch(handler)
	case "set-interval":
		handleSetInterval(handler)
	case "set-workers":
		handleSetWorkers(handler)
	case "--help", "-h", "help":
		cli.PrintHelp()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		cli.PrintHelp()
		os.Exit(1)
	}
}

func handleAdd(handler *cli.Handler) {
	name, url, err := cli.ParseAddCommand(os.Args[2:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := handler.HandleAdd(name, url); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to add feed: %v\n", err)
		os.Exit(1)
	}
}

func handleList(handler *cli.Handler) {
	num, err := cli.ParseListCommand(os.Args[2:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := handler.HandleList(num); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to list feeds: %v\n", err)
		os.Exit(1)
	}
}

func handleDelete(handler *cli.Handler) {
	name, err := cli.ParseDeleteCommand(os.Args[2:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := handler.HandleDelete(name); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to delete feed: %v\n", err)
		os.Exit(1)
	}
}

func handleArticles(handler *cli.Handler) {
	feedName, num, err := cli.ParseArticlesCommand(os.Args[2:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := handler.HandleArticles(feedName, num); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get articles: %v\n", err)
		os.Exit(1)
	}
}

func handleFetch(handler *cli.Handler) {
	if err := handler.HandleFetch(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to run aggregator: %v\n", err)
		os.Exit(1)
	}
}

func handleSetInterval(handler *cli.Handler) {
	duration, err := cli.ParseSetIntervalCommand(os.Args[2:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := handler.HandleSetInterval(duration); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to set interval: %v\n", err)
		os.Exit(1)
	}
}

func handleSetWorkers(handler *cli.Handler) {
	count, err := cli.ParseSetWorkersCommand(os.Args[2:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if err := handler.HandleSetWorkers(count); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to set workers: %v\n", err)
		os.Exit(1)
	}
}