package worker

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/chaitanraj/HookFlow-Webhook/server/internal/events"
	"github.com/chaitanraj/HookFlow-Webhook/server/internal/queue"
)

// max tries before dead letter
const MaxAttempts = 5

// what workers need from DB
type Store interface {
	GetDeliveryTarget(ctx context.Context, eventID string) (events.DeliveryTarget, error)
	RecordAttempt(ctx context.Context, a events.Attempt, newStatus events.Status) error
}

// what workers need from Redis
type JobQueue interface {
	Read(ctx context.Context, consumer string) (*queue.Message, error)
	Ack(ctx context.Context, id string) error
	ScheduleRetry(ctx context.Context, job queue.Job, delay time.Duration) error
	Reclaim(ctx context.Context, consumer string, minIdle time.Duration, count int64) ([]queue.Message, error)
}

// group of worker goroutines
type Pool struct {
	store     Store
	queue     JobQueue
	deliverer *Deliverer
	size      int
}

// build worker pool
func NewPool(store Store, q JobQueue, d *Deliverer, size int) *Pool {
	return &Pool{store: store, queue: q, deliverer: d, size: size}
}

// pick next status
func decideStatus(r Result, attempt int) events.Status {
	switch {
	case r.Success():
		return events.StatusDelivered
	case !r.Retryable() || attempt >= MaxAttempts:
		return events.StatusDeadLetter
	default:
		return events.StatusRetrying
	}
}

// start N workers, wait all
func (p *Pool) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for i := 1; i <= p.size; i++ {
		name := fmt.Sprintf("worker-%d", i)
		wg.Add(1)
		go func() {
			defer wg.Done()
			p.loop(ctx, name)
		}()
	}
	wg.Wait()
	log.Println("all workers stopped")
}

// one worker: read jobs forever
func (p *Pool) loop(ctx context.Context, name string) {
	for {
		if ctx.Err() != nil {
			return
		}

		msg, err := p.queue.Read(ctx, name)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("%s: read: %v", name, err)
			time.Sleep(time.Second)
			continue
		}
		if msg == nil {
			continue
		}

		p.handle(ctx, name, msg)
	}
}

// process one job end to end
func (p *Pool) handle(ctx context.Context, name string, msg *queue.Message) {
	job := msg.Job

	// load event + endpoint
	target, err := p.store.GetDeliveryTarget(ctx, job.EventID)
	if errors.Is(err, events.ErrEventNotFound) {
		log.Printf("%s: event %s not found, dropping", name, job.EventID)
		_ = p.queue.Ack(ctx, msg.ID)
		return
	}
	if err != nil {
		log.Printf("%s: load %s: %v", name, job.EventID, err)
		return
	}

	// idempotency guard
	if target.Status == events.StatusDelivered || target.Status == events.StatusDeadLetter {
		_ = p.queue.Ack(ctx, msg.ID)
		return
	}
	// send the webhook
	res := p.deliverer.Deliver(ctx, target)

	// shutting down, leave pending
	if ctx.Err() != nil {
		return
	}

	status := decideStatus(res, job.Attempt)
	// save attempt + status
	attempt := events.Attempt{
		EventID:    job.EventID,
		Number:     job.Attempt,
		StatusCode: res.StatusCode,
		Succeeded:  res.Success(),
		DurationMS: int(res.Duration.Milliseconds()),
		Error:      errText(res),
	}
	if err := p.store.RecordAttempt(ctx, attempt, status); err != nil {
		log.Printf("%s: record %s: %v", name, job.EventID, err)
		return
	}

	if status == events.StatusRetrying {
		// park for backoff retry
		next := queue.Job{EventID: job.EventID, Attempt: job.Attempt + 1}
		delay := backoff(job.Attempt)
		if err := p.queue.ScheduleRetry(ctx, next, delay); err != nil {
			log.Printf("%s: schedule retry %s: %v", name, job.EventID, err)
			return
		}
		log.Printf("%s: %s retry #%d in %s", name, job.EventID, next.Attempt, delay.Round(time.Millisecond))
	}

	// done: remove from pending
	_ = p.queue.Ack(ctx, msg.ID)
	log.Printf("%s: %s → %s (%d)", name, job.EventID, status, res.StatusCode)
}

// error text for DB
func errText(r Result) string {
	if r.Err != nil {
		return r.Err.Error()
	}
	return ""
}
