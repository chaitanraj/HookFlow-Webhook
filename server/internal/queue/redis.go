package queue

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/redis/go-redis/v9"
)

// shared stream/group names
const (
	StreamJobs   = "webhook_jobs"
	GroupWorkers = "delivery_workers"
)

// Redis client wrapper
type Queue struct {
	client *redis.Client
}

// create Redis connection
func New(ctx context.Context, redisURL string) (*Queue, error) {
	// parse URL into settings
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}

	// build client (not connected yet)
	client := redis.NewClient(opts)

	// test connection, fail fast
	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	return &Queue{client: client}, nil
}

// close all connections
func (q *Queue) Close() error {
	return q.client.Close()
}

// create consumer group once
func (q *Queue) EnsureGroup(ctx context.Context) error {
	// XGROUP CREATE ... MKSTREAM
	err := q.client.XGroupCreateMkStream(ctx, StreamJobs, GroupWorkers, "0").Err()

	// "already exists" is fine
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		return fmt.Errorf("create consumer group: %w", err)
	}
	return nil
}

// keeps errors import used
var _ = errors.New