package repository

import (
	"context"
	"fmt"
	"tickethub/services/event-service/internal/domain"

	"github.com/jackc/pgx/v5"
)

func (r *EventRepository) Create(
	ctx context.Context,
	event domain.Event,
	seats []domain.Seat,
) (*domain.Event, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	err = tx.QueryRow(ctx, `
		INSERT INTO events (id, title, category, city, venue, description, starts_at, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING created_at, updated_at
	`, event.ID, event.Title, event.Category, event.City, event.Venue, event.Description, event.StartsAt, event.CreatedBy,
	).Scan(&event.CreatedAt, &event.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert event: %w", err)
	}

	batch := &pgx.Batch{}
	for _, s := range seats {
		batch.Queue(`
		INSERT INTO seats (id, event_id, row_num, seat_num, price, status)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, s.ID, s.EventID, s.RowNum, s.SeatNum, s.Price, s.Status)
	}

	br := tx.SendBatch(ctx, batch)
	for range seats {
		if _, err := br.Exec(); err != nil {
			_ = br.Close()
			return nil, fmt.Errorf("insert seat: %w", err)
		}
	}

	if err := br.Close(); err != nil {
		return nil, fmt.Errorf("close batch: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return &event, nil

}
