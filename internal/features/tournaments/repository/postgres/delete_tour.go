package repository_postgres

import (
	"context"
	"fmt"
)

func (r *Repository) DeleteTour(ctx context.Context, id int64)  error{
	query := `
	DELETE FROM tournaments 
	WHERE id = $1
	`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repository: delete tournament: %w", err)
	}

	count, _ := res.RowsAffected()
	if count == 0 {
		return fmt.Errorf("repository: tournament not found")
	}

	return nil
}