package repository_postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	core_errors "github.com/thgonex/tournament-tracker/internal/core/errors"
	"github.com/thgonex/tournament-tracker/internal/domain"
)

func (r *Repository) UpdateTour(ctx context.Context, id int64, tour domain.TournamentUpdate) (domain.Tournament, error) {
	setValues := []string{}
	args := []any{}
	argID := 1

	if tour.Name != nil {
		setValues = append(setValues, fmt.Sprintf("name = $%d", argID))
		args = append(args, *tour.Name)
		argID++
	}

	if tour.Game != nil {
		setValues = append(setValues, fmt.Sprintf("game = $%d", argID))
		args = append(args, *tour.Game)
		argID++
	}

	if tour.PrizePool != nil {
		setValues = append(setValues, fmt.Sprintf("prize_pool = $%d", argID))
		args = append(args, *tour.PrizePool)
		argID++
	}

	if len(setValues) == 0{
		return  domain.Tournament{}, fmt.Errorf("repository: nothing to update")
	}

	query := fmt.Sprintf(`
		UPDATE tournaments
		SET %s
		WHERE id = $%d
		RETURNING id, name, game, prize_pool, status, created_at
	`, strings.Join(setValues, ", "), argID)

	args = append(args, id)

	rows := r.db.QueryRowContext(ctx, query, args...)
	var tourModel domain.Tournament
	err := rows.Scan(&tourModel.ID, &tourModel.Name, &tourModel.Game,
		&tourModel.PrizePool, &tourModel.Status, &tourModel.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.Tournament{}, core_errors.ErrNotFound
	}

	if err != nil {
		return domain.Tournament{}, fmt.Errorf("repository: update/scan tournament: %w", err)
	}

	return tourModel, nil
}
