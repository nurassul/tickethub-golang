package repository

import (
	"context"
	"tickethub/services/event-service/internal/domain"
)

func (r *EventRepository) UpdateEvent(
	ctx context.Context,
	event domain.Event,
) (*domain.Event, error) {

	query := `
		UPDATE events
		SET title = $1, category = $2, city = $3, venue = $4, 
		    description = $5, starts_at = $6, updated_at = NOW()
		WHERE id = $7
		RETURNING ` + eventColumns

	return scanEvent(r.pool.QueryRow(ctx, query,
		event.Title, event.Category, event.City, event.Venue,
		event.Description, event.StartsAt, event.ID))

}
