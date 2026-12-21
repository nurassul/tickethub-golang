package repository

import (
	"context"
	"fmt"
	"strings"
	"tickethub/services/event-service/internal/domain"
	"tickethub/services/event-service/internal/domain/filter"
)

func (r *EventRepository) List(
	ctx context.Context,
	f filter.EventFilter,
) ([]domain.Event, error) {
	query := "SELECT " + eventColumns + " FROM events"

	var conditions []string
	var args []any

	if f.City != "" {
		args = append(args, f.City)
		conditions = append(conditions, fmt.Sprintf("city = $%d", len(args)))
	}

	if f.Category != "" {
		args = append(args, f.Category)
		conditions = append(conditions, fmt.Sprintf("category = $%d", len(args)))
	}

	if f.Query != "" {
		args = append(args, "%"+f.Query+"%")
		conditions = append(conditions, fmt.Sprintf("title ILIKE $%d", len(args)))
	}

	if len(conditions) > 0 {
		query += "WHERE " + strings.Join(conditions, " AND ")
	}
	query += "ORDER BY starts_at ASC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.Event
	for rows.Next() {
		ev, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, *ev)
	}

	return events, rows.Err()
}
