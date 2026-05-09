package repository_postgres

import (
	"context"
	"fmt"

	"github.com/thgonex/tournament-tracker/internal/domain"
)

func (r *Repository) GetTours(ctx context.Context) ([]domain.Tournament, error) {
	query := `
	SELECT id, name, game, prize_pool, status, created_at
	FROM tournaments
	ORDER BY id ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("repository: exec select query: %w", err)
	}
	defer rows.Close()

	var tours []domain.Tournament
	for rows.Next() {
		var tour domain.Tournament

		if err := rows.Scan(
			&tour.ID,
			&tour.Name,
			&tour.Game,
			&tour.PrizePool,
			&tour.Status,
			&tour.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("repository: scan row: %w", err)
		}

		tours = append(tours, tour)
	}

	return tours, nil
}
