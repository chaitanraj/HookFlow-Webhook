package worker

import (
	"context"
	"log"
	"time"
)

// consumer name for rescues
const reclaimerName = "reclaimer"

// rescues jobs from dead workers
type Reclaimer struct {
	pool     *Pool
	interval time.Duration
	minIdle  time.Duration
	batch    int64
}

// build reclaimer
func NewReclaimer(p *Pool) *Reclaimer {
	return &Reclaimer{
		pool:     p,
		interval: 30 * time.Second,
		minIdle:  60 * time.Second,
		batch:    100,
	}
}

// rescue stuck jobs every tick
func (r *Reclaimer) Run(ctx context.Context) {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("reclaimer stopped")
			return
		case <-ticker.C:
		}

		msgs, err := r.pool.queue.Reclaim(ctx, reclaimerName, r.minIdle, r.batch)
		if err != nil {
			log.Printf("reclaimer: %v", err)
			continue
		}
		if len(msgs) > 0 {
			log.Printf("reclaimer: rescued %d stuck jobs", len(msgs))
		}

		// same path as normal jobs
		for i := range msgs {
			if ctx.Err() != nil {
				return
			}
			r.pool.handle(ctx, reclaimerName, &msgs[i])
		}
	}
}
