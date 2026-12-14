package dispatcher

import (
	"context"
	"log"
	"time"

	"github.com/chaitanraj/HookFlow-Webhook/server/internal/queue"
)

// what dispatcher needs from DB
type OutboxStore interface {
	ProcessOutbox(ctx context.Context, limit int,
		publish func(ctx context.Context, eventID string) error) (int, error)
}

// outbox → Redis mover
type Dispatcher struct {
	store    OutboxStore
	queue    *queue.Queue
	interval time.Duration
	batch    int
}

// build dispatcher
func New(store OutboxStore, q *queue.Queue) *Dispatcher {
	return &Dispatcher{
		store:    store,
		queue:    q,
		interval: time.Second,
		batch:    100,
	}
}

// poll outbox until shutdown
func (d *Dispatcher) Run(ctx context.Context) {
	ticker := time.NewTicker(d.interval)
	defer ticker.Stop()

	for {
		// wait tick or shutdown
		select {
		case <-ctx.Done():
			log.Println("dispatcher stopped")
			return
		case <-ticker.C:
		}
		// drain all pending batches
		for {
			n, err := d.store.ProcessOutbox(ctx, d.batch, d.publish)
			if err != nil {
				log.Printf("dispatcher: %v", err)
				break
			}
			if n > 0 {
				log.Printf("dispatcher: published %d jobs", n)
			}
			if n < d.batch {
				break
			}
		}
	}
}

// send one job to Redis
func (d *Dispatcher) publish(ctx context.Context, eventID string) error {
	_, err := d.queue.Publish(ctx, queue.Job{EventID: eventID, Attempt: 1})
	return err
}
