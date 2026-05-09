package tournaments_service

import (
	"context"

	"github.com/thgonex/tournament-tracker/internal/domain"
)

type TourRepository interface{
	CreateTour(ctx context.Context, tour domain.Tournament) (domain.Tournament, error)
	GetTours(ctx context.Context) ([]domain.Tournament, error)
	DeleteTour(ctx context.Context, id int64) error
	UpdateTour(ctx context.Context, id int64, tour domain.TournamentUpdate) (domain.Tournament, error)
}

type TourService struct {
	tourRepo TourRepository
}

func NewTourService (tourRepo TourRepository) *TourService {
	return &TourService{
		tourRepo: tourRepo,
	}
}