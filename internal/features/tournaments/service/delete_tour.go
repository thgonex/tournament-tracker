package tournaments_service

import (
	"context"
	"fmt"
)

func (s *TourService) DeleteTour(ctx context.Context, id int64) error {
	err := s.tourRepo.DeleteTour(ctx, id)
	if err != nil {
		return fmt.Errorf("service: delete tournament: %w", err)
	}

	return nil
}