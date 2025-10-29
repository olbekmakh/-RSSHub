package main

import (
	"context"
	"log"
	"rsshub/internal/adapter/storage"
	"rsshub/internal/app"
	"rsshub/internal/config"
	"rsshub/internal/adapter/cli"
)

func main() {
	cfg := config.Load()
	db := storage.NewPostgresStorage(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)

	feedUC := app.NewFeedUseCase(db)
	articleUC := app.NewArticleUseCase(db)
	aggregator := app.NewAggregator(db, db, cfg.FetchInterval, cfg.WorkerCount)

	ctx := context.Background()
	aggregator.Start(ctx)

	cli := cli.NewCLI(ctx, feedUC, articleUC, aggregator)
	cli.Run()

	log.Println("RSSHub is running...")
	select {}
}
