package tournaments_service

import (
	"context"
	"fmt"

	"github.com/thgonex/tournament-tracker/internal/domain"
)

func (s TourService) GetTours(ctx context.Context) ([]domain.Tournament, error) {
	tours, err := s.tourRepo.GetTours(ctx)
	if err != nil {
		return nil, fmt.Errorf("service: get all tournaments: %w", err)
	}
	return tours, nil
}