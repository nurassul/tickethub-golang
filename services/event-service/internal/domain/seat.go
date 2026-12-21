package domain

import (
	"time"

	"github.com/google/uuid"
)

type SeatStatus string

const (
	SeatStatusFree     SeatStatus = "free"
	SeatStatusReserved SeatStatus = "reserved"
	SeatStatusSold     SeatStatus = "sold"
)

type Seat struct {
	ID        uuid.UUID  `json:"id"`
	EventID   uuid.UUID  `json:"event_id"`
	RowNum    int        `json:"row_num"`
	SeatNum   int        `json:"seat_num"`
	Price     int64      `json:"price"`
	Status    SeatStatus `json:"status"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type ReservedSeatInfo struct {
	SeatID     uuid.UUID `json:"seat_id"`
	EventID    uuid.UUID `json:"event_id"`
	EventTitle string    `json:"event_title"`
	RowNum     int       `json:"row_num"`
	SeatNum    int       `json:"seat_num"`
	Price      int64     `json:"price"`
}
