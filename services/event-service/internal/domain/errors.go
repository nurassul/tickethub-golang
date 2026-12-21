package domain

import "errors"

var (
	ErrNotFound         = errors.New("not found")
	ErrSeatAlreadyTaken = errors.New("seat already has taken")
	ErrForbidden        = errors.New("forbidden")
)
