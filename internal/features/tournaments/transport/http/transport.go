package tournaments_http_transport

import (
	"context"

	core_logger "github.com/thgonex/tournament-tracker/internal/core/logger"
	"github.com/thgonex/tournament-tracker/internal/domain"
)

type TourHTTPHandler struct {
	tourService TourService
	l *core_logger.Logger
}

type TourService interface{
	CreateTour(ctx context.Context, tour domain.Tournament) (domain.Tournament, error)
	GetTours(ctx context.Context) ([]domain.Tournament, error)
	DeleteTour(ctx context.Context, id int64) error
	UpdateTour(ctx context.Context, id int64, tour domain.TournamentUpdate) (domain.Tournament, error)
}

func NewTourHTTPHandler(tourService TourService, l *core_logger.Logger) *TourHTTPHandler {
	return &TourHTTPHandler{
		tourService: tourService,
		l: l,
	}
}