package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/chaitanraj/HookFlow-Webhook/server/internal/config"
	"github.com/chaitanraj/HookFlow-Webhook/server/internal/queue"
	"github.com/chaitanraj/HookFlow-Webhook/server/internal/store"
	"github.com/chaitanraj/HookFlow-Webhook/server/internal/worker"
)

// how many worker goroutines
const workerCount = 10

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	q, err := queue.New(ctx, cfg.RedisURL)
	if err != nil {
		return err
	}
	defer q.Close()

	if err := q.EnsureGroup(ctx); err != nil {
		return err
	}
	deliverer := worker.NewDeliverer(10 * time.Second)
	pool := worker.NewPool(db, q, deliverer, workerCount)
	// start retry scheduler
	sched := worker.NewScheduler(q)
	go sched.Run(ctx)
	// start crash recovery
	rc := worker.NewReclaimer(pool)
	go rc.Run(ctx)

	log.Printf("starting %d workers", workerCount)
	pool.Run(ctx)
	return nil
}
