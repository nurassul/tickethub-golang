package repository

import "github.com/jackc/pgx/v5/pgxpool"

const (
	seatColumns = `
        id,
        event_id,
		row_num,
		seat_num,
		price,
		status,
        updated_at
    `
)

type SeatRepository struct {
	pool *pgxpool.Pool
}

func NewSeatRepository(
	pool *pgxpool.Pool,
) *SeatRepository {
	return &SeatRepository{
		pool: pool,
	}
}
