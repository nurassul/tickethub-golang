package service

import "time"

type CreateEventRequest struct {
	Title       string    `json:"title" binding:"required"`
	Category    string    `json:"category" binding:"required"`
	City        string    `json:"city" binding:"required"`
	Venue       string    `json:"venue" binding:"required"`
	Description string    `json:"description"`
	StartsAt    time.Time `json:"starts_at" binding:"required"`
	Rows        int       `json:"rows" binding:"required,min=1,max=50"`
	SeatsPerRow int       `json:"seats_per_row" binding:"required,min=1,max=50"`
	Price       int64     `json:"price" binding:"required"`
}

type UpdateEventRequest struct {
	Title       string    `json:"title" binding:"required"`
	Category    string    `json:"category" binding:"required"`
	City        string    `json:"city" binding:"required"`
	Venue       string    `json:"venue" binding:"required"`
	Description string    `json:"description"`
	StartsAt    time.Time `json:"starts_at" binding:"required"`
}
