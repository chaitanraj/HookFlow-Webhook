package queue

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// one delivery ticket
type Job struct {
	EventID string
	Attempt int
}

// add job to stream
func (q *Queue) Publish(ctx context.Context, job Job) (string, error) {
	id, err := q.client.XAdd(ctx, &redis.XAddArgs{
		Stream: StreamJobs,
		Values: map[string]any{
			"event_id": job.EventID,
			"attempt":  job.Attempt,
		},
	}).Result()
	if err != nil {
		return "", fmt.Errorf("xadd: %w", err)
	}
	return id, nil
}
