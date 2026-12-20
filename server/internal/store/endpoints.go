package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/chaitanraj/HookFlow-Webhook/server/internal/events"
)

// save new destination
func (s *Store) CreateEndpoint(ctx context.Context, id, url, secret string) (time.Time, error) {
	var createdAt time.Time
	err := s.pool.QueryRow(ctx,
		`INSERT INTO endpoints (id, url, signing_secret)
		 VALUES ($1, $2, $3)
		 RETURNING created_at`,
		id, url, secret,
	).Scan(&createdAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return time.Time{}, events.ErrEndpointExists
		}
		return time.Time{}, fmt.Errorf("create endpoint: %w", err)
	}
	return createdAt, nil
}