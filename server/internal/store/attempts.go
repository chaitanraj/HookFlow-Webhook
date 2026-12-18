package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/chaitanraj/HookFlow-Webhook/server/internal/events"
)

// load event + endpoint
func (s *Store) GetDeliveryTarget(ctx context.Context, eventID string) (events.DeliveryTarget, error) {
	var t events.DeliveryTarget
	var status string

	err := s.pool.QueryRow(ctx,
		`SELECT e.id, e.event_type, e.payload, e.status, ep.url, ep.signing_secret
		 FROM events e
		 JOIN endpoints ep ON ep.id = e.endpoint_id
		 WHERE e.id = $1`,
		eventID,
	).Scan(&t.EventID, &t.EventType, &t.Payload, &status, &t.URL, &t.Secret)
	if errors.Is(err, pgx.ErrNoRows) {
		return events.DeliveryTarget{}, events.ErrEventNotFound
	}
	if err != nil {
		return events.DeliveryTarget{}, fmt.Errorf("get delivery target: %w", err)
	}

	t.Status = events.Status(status)
	return t, nil
}

// save attempt, update status
func (s *Store) RecordAttempt(ctx context.Context, a events.Attempt, newStatus events.Status) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// insert attempt row
	_, err = tx.Exec(ctx,
		`INSERT INTO delivery_attempts
		   (event_id, attempt_number, status_code, succeeded, duration_ms, error)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (event_id, attempt_number) DO NOTHING`,
		a.EventID, a.Number, nullInt(a.StatusCode), a.Succeeded, a.DurationMS, nullString(a.Error),
	)
	if err != nil {
		return fmt.Errorf("insert attempt: %w", err)
	}
	// update event status
	_, err = tx.Exec(ctx,
		`UPDATE events
		 SET status = $2, attempt_count = $3, updated_at = now()
		 WHERE id = $1 AND status <> 'delivered'`,
		a.EventID, string(newStatus), a.Number,
	)
	if err != nil {
		return fmt.Errorf("update event: %w", err)
	}

	return tx.Commit(ctx)
}

// 0 → NULL
func nullInt(n int) any {
	if n == 0 {
		return nil
	}
	return n
}

// "" → NULL
func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}
