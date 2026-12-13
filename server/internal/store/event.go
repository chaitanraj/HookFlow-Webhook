package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/chaitanraj/HookFlow-Webhook/server/internal/events"
)

func (s *Store) CreateEvent(ctx context.Context, e events.Event) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx,
		`INSERT INTO events (id, endpoint_id, event_type, payload, status, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $6)`,
		e.ID, e.EndpointID, e.EventType, string(e.Payload), string(e.Status), e.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return events.ErrEndpointNotFound
		}
		return fmt.Errorf("insert event: %w", err)
	}

	_, err = tx.Exec(ctx, `INSERT INTO outbox (event_id) VALUES ($1)`, e.ID)
	if err != nil {
		return fmt.Errorf("insert outbox: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
