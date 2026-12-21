package repository

import (
	"context"
	"tickethub/services/event-service/internal/domain"

	"github.com/google/uuid"
)

func (r *SeatRepository) MarkSold(ctx context.Context, seatID uuid.UUID,
) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE seats SET status = $1, updated_at = NOW()
		WHERE id = $2
	`, domain.SeatStatusSold, seatID)

	return err
}
