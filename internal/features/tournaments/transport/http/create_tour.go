package tournaments_http_transport

import (
	"net/http"

	core_errors "github.com/thgonex/tournament-tracker/internal/core/errors"
	core_http_middleware "github.com/thgonex/tournament-tracker/internal/core/transport/http/middleware"
	"github.com/thgonex/tournament-tracker/internal/core/transport/http/request"
	"github.com/thgonex/tournament-tracker/internal/core/transport/http/response"
	"github.com/thgonex/tournament-tracker/internal/domain"
	"go.uber.org/zap"
)

type createDTO struct {
	Name      string `json:"name" validate:"required,min=3,max=50"`
	Game      string `json:"game" validate:"required,min=3,max=50"`
	PrizePool int    `json:"prize_pool" validate:"required"`
}

func (h *TourHTTPHandler) CreateTour(rw http.ResponseWriter, r *http.Request) {
	reqID := r.Context().Value(core_http_middleware.RequestIDKey)

	var req createDTO
	if err := request.DecodeJSONRequest(r, &req); err != nil {
		core_errors.WriteError(rw, http.StatusBadRequest, "invalid request")
		return
	}

	tourModel := domain.Tournament{
		Name:      req.Name,
		Game:      req.Game,
		PrizePool: req.PrizePool,
		Status:    "new",
	}

	tour, err := h.tourService.CreateTour(r.Context(), tourModel)
	if err != nil {
		h.l.Error("failed to create tournament",
			zap.Error(err),
			zap.Any("request_id", reqID),
			zap.String("method", r.Method),
			zap.String("url", r.URL.String()),
		)
		core_errors.WriteError(rw, http.StatusInternalServerError, "internal server error")
		return
	}

	if err := response.EncodeJson(rw, tour, http.StatusCreated); err != nil {
		h.l.Error("failed to encode/send json response",
			zap.Error(err),
			zap.Any("request_id", reqID),
		)
		return
	}
}
