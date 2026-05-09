package tournaments_service

import (
	"context"
	"fmt"

	"github.com/thgonex/tournament-tracker/internal/domain"
)

func (s *TourService) UpdateTour(ctx context.Context, id int64, tour domain.TournamentUpdate) (domain.Tournament, error) {
	tourModel, err := s.tourRepo.UpdateTour(ctx, id, tour)
	if err != nil {
		return domain.Tournament{}, fmt.Errorf("service: update tournament: %w", err)
	}

	return tourModel, nil
}