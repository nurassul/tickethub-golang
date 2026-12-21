package repository

import (
	"context"
	"tickethub/services/event-service/internal/domain"

	"github.com/google/uuid"
)

func (r *SeatRepository) FindSeatByEventId(
	ctx context.Context,
	eventID uuid.UUID,
) ([]domain.Seat, error) {
	rows, err := r.pool.Query(ctx, `
	SELECT `+seatColumns+`
	FROM seats
	WHERE event_id = $1
	ORDER BY row_num ASC, seat_num ASC
	`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var seats []domain.Seat
	for rows.Next() {
		var s domain.Seat
		if err := rows.Scan(
			&s.ID,
			&s.EventID,
			&s.RowNum,
			&s.SeatNum,
			&s.Price,
			&s.Status,
			&s.UpdatedAt,
		); err != nil {
			return nil, err
		}

		seats = append(seats, s)
	}

	return seats, rows.Err()
}
