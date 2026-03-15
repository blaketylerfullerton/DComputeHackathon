package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/blakefullerton/dcompute/internal/config"
	"github.com/blakefullerton/dcompute/internal/queue"
	"github.com/blakefullerton/dcompute/internal/store"
	"github.com/blakefullerton/dcompute/internal/worker"
)

func main() {
	cfg := config.Load()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	db, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	q, err := queue.New(ctx, cfg.RedisAddr)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	defer q.Close()

	w := worker.New(db, q, cfg)

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		log.Println("received shutdown signal")
		cancel()
	}()

	if err := w.Run(ctx); err != nil && err != context.Canceled {
		log.Fatalf("worker: %v", err)
	}
}
