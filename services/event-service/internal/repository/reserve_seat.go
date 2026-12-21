package repository

import (
	"context"
	"errors"
	"tickethub/services/event-service/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *SeatRepository) Reserve(
	ctx context.Context,
	seatID uuid.UUID,
) (*domain.ReservedSeatInfo, error) {
	var info domain.ReservedSeatInfo
	err := r.pool.QueryRow(ctx, `
		UPDATE seats s
		SET status = $1, updated_at = NOW()
		FROM events e
		WHERE s.id = $2 AND s.status = $3 AND e.id = s.event_id
		RETURNING s.id, s.event_id, e.title, s.row_num, s.seat_num, s.price
	`, domain.SeatStatusReserved, seatID, domain.SeatStatusFree).Scan(
		&info.SeatID, &info.EventID, &info.EventTitle, &info.RowNum, &info.SeatNum, &info.Price,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			var exists bool
			if err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM seats WHERE id = $1)`, seatID).Scan(&exists); err != nil {
				return nil, err
			}

			if !exists {
				return nil, domain.ErrNotFound
			}

			return nil, domain.ErrSeatAlreadyTaken
		}

		return nil, err
	}
	return &info, nil
}
