package worker

import (
	"context"
	"log"
	"math/rand"
	"time"
)

// retry delay limits
const (
	baseDelay = 2 * time.Second
	maxDelay  = 10 * time.Minute
)

// 2s, 4s, 8s... plus jitter
func backoff(attempt int) time.Duration {
	d := baseDelay << (attempt - 1)
	if d <= 0 || d > maxDelay {
		d = maxDelay
	}
	jitter := time.Duration(rand.Int63n(int64(d)/5 + 1))
	return d + jitter
}

// what scheduler needs from Redis
type RetryQueue interface {
	PromoteDue(ctx context.Context, limit int64) (int, error)
}

// moves due retries to stream
type Scheduler struct {
	queue    RetryQueue
	interval time.Duration
	batch    int64
}

// build scheduler
func NewScheduler(q RetryQueue) *Scheduler {
	return &Scheduler{queue: q, interval: time.Second, batch: 100}
}

// promote due retries every tick
func (s *Scheduler) Run(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("retry scheduler stopped")
			return
		case <-ticker.C:
		}

		n, err := s.queue.PromoteDue(ctx, s.batch)
		if err != nil {
			log.Printf("retry scheduler: %v", err)
			continue
		}
		if n > 0 {
			log.Printf("retry scheduler: requeued %d jobs", n)
		}
	}
}
