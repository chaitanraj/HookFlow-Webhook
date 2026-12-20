package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/chaitanraj/HookFlow-Webhook/server/internal/events"
)

// list events, newest first
func (s *Store) ListEvents(ctx context.Context, status string, limit int) ([]events.EventSummary, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, endpoint_id, event_type, status, attempt_count, created_at, updated_at
		 FROM events
		 WHERE ($1 = '' OR status = $1)
		 ORDER BY created_at DESC
		 LIMIT $2`,
		status, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}
	defer rows.Close()

	list := []events.EventSummary{}
	for rows.Next() {
		var e events.EventSummary
		var st string
		if err := rows.Scan(&e.ID, &e.EndpointID, &e.EventType, &st,
			&e.AttemptCount, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}
		e.Status = events.Status(st)
		list = append(list, e)
	}
	return list, rows.Err()
}

// one event with all attempts
func (s *Store) GetEvent(ctx context.Context, id string) (events.EventDetail, error) {
	var d events.EventDetail
	var st string

	err := s.pool.QueryRow(ctx,
		`SELECT id, endpoint_id, event_type, status, attempt_count, created_at, updated_at, payload
		 FROM events WHERE id = $1`,
		id,
	).Scan(&d.ID, &d.EndpointID, &d.EventType, &st,
		&d.AttemptCount, &d.CreatedAt, &d.UpdatedAt, &d.Payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return events.EventDetail{}, events.ErrEventNotFound
	}
	if err != nil {
		return events.EventDetail{}, fmt.Errorf("get event: %w", err)
	}
	d.Status = events.Status(st)
		rows, err := s.pool.Query(ctx,
		`SELECT attempt_number, status_code, succeeded, duration_ms, error, created_at
		 FROM delivery_attempts
		 WHERE event_id = $1
		 ORDER BY attempt_number`,
		id,
	)
	if err != nil {
		return events.EventDetail{}, fmt.Errorf("get attempts: %w", err)
	}
	defer rows.Close()

	d.Attempts = []events.AttemptView{}
	for rows.Next() {
		var a events.AttemptView
		if err := rows.Scan(&a.Number, &a.StatusCode, &a.Succeeded,
			&a.DurationMS, &a.Error, &a.CreatedAt); err != nil {
			return events.EventDetail{}, fmt.Errorf("scan attempt: %w", err)
		}
		d.Attempts = append(d.Attempts, a)
	}
	return d, rows.Err()
}

// reset dead letter for replay
func (s *Store) MarkForReplay(ctx context.Context, id string) (int, error) {
	var attempts int
	err := s.pool.QueryRow(ctx,
		`UPDATE events
		 SET status = 'queued', updated_at = now()
		 WHERE id = $1 AND status = 'dead_letter'
		 RETURNING attempt_count`,
		id,
	).Scan(&attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, events.ErrNotReplayable
	}
	if err != nil {
		return 0, fmt.Errorf("mark replay: %w", err)
	}
	return attempts, nil
}