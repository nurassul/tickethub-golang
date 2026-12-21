package repository

import (
	"context"
	"tickethub/services/event-service/internal/domain"

	"github.com/google/uuid"
)

func (r *EventRepository) DeleteEvent(
	ctx context.Context,
	eventID uuid.UUID,
) error {
	res, err := r.pool.Exec(ctx, `DELETE FROM events WHERE id = $1`, eventID)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	return nil
}
