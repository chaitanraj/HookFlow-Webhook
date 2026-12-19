package queue

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// job plus its stream ID
type Message struct {
	ID  string
	Job Job
}

// wait for next job
func (q *Queue) Read(ctx context.Context, consumer string) (*Message, error) {
	streams, err := q.client.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    GroupWorkers,
		Consumer: consumer,
		Streams:  []string{StreamJobs, ">"},
		Count:    1,
		Block:    5 * time.Second,
	}).Result()

	// timeout, no job
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("xreadgroup: %w", err)
	}

	msg := streams[0].Messages[0]
	job, err := parseJob(msg.Values)
	if err != nil {
		return nil, err
	}
	return &Message{ID: msg.ID, Job: job}, nil
}

// Redis fields → Job
func parseJob(values map[string]any) (Job, error) {
	eventID, _ := values["event_id"].(string)
	attemptStr, _ := values["attempt"].(string)

	attempt, err := strconv.Atoi(attemptStr)
	if err != nil {
		return Job{}, fmt.Errorf("bad attempt %q: %w", attemptStr, err)
	}
	return Job{EventID: eventID, Attempt: attempt}, nil
}

// mark job finished
func (q *Queue) Ack(ctx context.Context, id string) error {
	return q.client.XAck(ctx, StreamJobs, GroupWorkers, id).Err()
}

// rescue stuck pending jobs
func (q *Queue) Reclaim(ctx context.Context, consumer string, minIdle time.Duration, count int64) ([]Message, error) {
	msgs, _, err := q.client.XAutoClaim(ctx, &redis.XAutoClaimArgs{
		Stream:   StreamJobs,
		Group:    GroupWorkers,
		Consumer: consumer,
		MinIdle:  minIdle,
		Start:    "0-0",
		Count:    count,
	}).Result()
	if err != nil {
		return nil, fmt.Errorf("xautoclaim: %w", err)
	}

	out := make([]Message, 0, len(msgs))
	for _, m := range msgs {
		job, err := parseJob(m.Values)
		if err != nil {
			// unreadable: drop it
			_ = q.Ack(ctx, m.ID)
			continue
		}
		out = append(out, Message{ID: m.ID, Job: job})
	}
	return out, nil
}
