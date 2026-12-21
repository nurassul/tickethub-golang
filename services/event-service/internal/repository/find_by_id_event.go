package repository

import (
	"context"
	"tickethub/services/event-service/internal/domain"

	"github.com/google/uuid"
)

func (r *EventRepository) FindByID(
	ctx context.Context,
	eventID uuid.UUID,
) (*domain.Event, error) {

	query := `
	SELECT ` + eventColumns + `
	FROM events
	WHERE id = $1
	`

	return scanEvent(
		r.pool.QueryRow(ctx, query, eventID))

}
