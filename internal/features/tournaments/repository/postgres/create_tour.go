package repository_postgres

import (
	"context"
	"fmt"

	"github.com/thgonex/tournament-tracker/internal/domain"
)

func (r *Repository) CreateTour(ctx context.Context, tour domain.Tournament) (domain.Tournament, error) {
	query := `
	INSERT INTO tournaments (name, game, prize_pool)
	VALUES ($1, $2, $3)
	RETURNING id, name, game, prize_pool, status, created_at;
	`

	rows := r.db.QueryRowContext(ctx, query, tour.Name, tour.Game, tour.PrizePool)
	
	var got_tour domain.Tournament
	if err := rows.Scan(
		&got_tour.ID,
		&got_tour.Name,
		&got_tour.Game,
		&got_tour.PrizePool,
		&got_tour.Status,
		&got_tour.CreatedAt,
	); err != nil {
		return domain.Tournament{}, fmt.Errorf("repository: scan tour: %w", err)
	}

	return got_tour, nil
}