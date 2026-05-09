package tournaments_service

import (
	"context"
	"fmt"

	"github.com/thgonex/tournament-tracker/internal/domain"
)


func (s *TourService) CreateTour(ctx context.Context, tour domain.Tournament) (domain.Tournament, error) {
	tour, err := s.tourRepo.CreateTour(ctx, tour)
	if err != nil {
		return domain.Tournament{}, fmt.Errorf("service: create tournament: %w", err)
	}

	return tour, nil
}