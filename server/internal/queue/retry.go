package queue

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// sorted set of waiting retries
const RetryQueue = "retry_queue"

// park job until due
func (q *Queue) ScheduleRetry(ctx context.Context, job Job, delay time.Duration) error {
	due := time.Now().Add(delay).UnixMilli()
	member := fmt.Sprintf("%s:%d", job.EventID, job.Attempt)

	return q.client.ZAdd(ctx, RetryQueue, redis.Z{
		Score:  float64(due),
		Member: member,
	}).Err()
}

// move due retries to stream
func (q *Queue) PromoteDue(ctx context.Context, limit int64) (int, error) {
	now := time.Now().UnixMilli()

	members, err := q.client.ZRangeByScore(ctx, RetryQueue, &redis.ZRangeBy{
		Min:   "-inf",
		Max:   strconv.FormatInt(now, 10),
		Count: limit,
	}).Result()
	if err != nil {
		return 0, fmt.Errorf("zrangebyscore: %w", err)
	}

	moved := 0
	for _, m := range members {
		// claim it: only one wins
		removed, err := q.client.ZRem(ctx, RetryQueue, m).Result()
		if err != nil {
			return moved, fmt.Errorf("zrem: %w", err)
		}
		if removed == 0 {
			continue
		}

		job, err := parseMember(m)
		if err != nil {
			continue
		}

		// back onto main stream
		if _, err := q.Publish(ctx, job); err != nil {
			q.client.ZAdd(ctx, RetryQueue, redis.Z{Score: float64(now), Member: m})
			return moved, err
		}
		moved++
	}
	return moved, nil
}

// "evt_123:2" → Job
func parseMember(m string) (Job, error) {
	i := strings.LastIndex(m, ":")
	if i < 0 {
		return Job{}, fmt.Errorf("bad retry member %q", m)
	}
	attempt, err := strconv.Atoi(m[i+1:])
	if err != nil {
		return Job{}, fmt.Errorf("bad attempt in %q: %w", m, err)
	}
	return Job{EventID: m[:i], Attempt: attempt}, nil
}
