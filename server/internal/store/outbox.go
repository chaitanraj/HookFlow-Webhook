package store

import (
	"context"
	"fmt"
)

// one pending outbox row
type outboxItem struct {
	id      int64
	eventID string
}

// publish pending outbox rows
func (s *Store) ProcessOutbox(
	ctx context.Context,
	limit int,
	publish func(ctx context.Context, eventID string) error,
) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// lock unpublished rows
	rows, err := tx.Query(ctx,
		`SELECT id, event_id FROM outbox
		 WHERE published_at IS NULL
		 ORDER BY id
		 LIMIT $1
		 FOR UPDATE SKIP LOCKED`,
		limit,
	)
	if err != nil {
		return 0, fmt.Errorf("select outbox: %w", err)
	}

	// read all rows first
	var items []outboxItem
	for rows.Next() {
		var it outboxItem
		if err := rows.Scan(&it.id, &it.eventID); err != nil {
			rows.Close()
			return 0, fmt.Errorf("scan outbox: %w", err)
		}
		items = append(items, it)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("read outbox: %w", err)
	}

	// push each, mark published
	for _, it := range items {
		if err := publish(ctx, it.eventID); err != nil {
			return 0, fmt.Errorf("publish %s: %w", it.eventID, err)
		}
		if _, err := tx.Exec(ctx,
			`UPDATE outbox SET published_at = now() WHERE id = $1`, it.id,
		); err != nil {
			return 0, fmt.Errorf("mark published: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	return len(items), nil
}

