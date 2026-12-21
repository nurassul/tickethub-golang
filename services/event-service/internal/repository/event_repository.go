package repository

import (
	"errors"
	"tickethub/services/event-service/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	eventColumns = `
        id,
        title,
		category,
		city,
		venue,
 		description,
		starts_at,
		created_by,
        created_at,
        updated_at
    `
)

type EventRepository struct {
	pool *pgxpool.Pool
}

func NewEventRepository(
	pool *pgxpool.Pool,
) *EventRepository {
	return &EventRepository{
		pool: pool,
	}
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEvent(
	row rowScanner,
) (*domain.Event, error) {
	var event domain.Event

	err := row.Scan(
		&event.ID,
		&event.Title,
		&event.Category,
		&event.City,
		&event.Venue,
		&event.Description,
		&event.StartsAt,
		&event.CreatedBy,
		&event.CreatedAt,
		&event.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}

		return nil, err
	}

	return &event, nil
}
