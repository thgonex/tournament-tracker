package tournaments_http_transport

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	core_errors "github.com/thgonex/tournament-tracker/internal/core/errors"
	core_http_middleware "github.com/thgonex/tournament-tracker/internal/core/transport/http/middleware"
	"github.com/thgonex/tournament-tracker/internal/core/transport/http/request"
	"github.com/thgonex/tournament-tracker/internal/core/transport/http/response"
	"github.com/thgonex/tournament-tracker/internal/domain"
	"go.uber.org/zap"
)

type updateDTO struct {
	Name      *string `json:"name" validate:"omitempty,min=3,max=50"`
	Game      *string `json:"game" validate:"omitempty,min=3,max=50"`
	PrizePool *int    `json:"prize_pool" validate:"omitempty"`
}

func (h *TourHTTPHandler) UpdateTour(rw http.ResponseWriter, r *http.Request) {
	reqID := r.Context().Value(core_http_middleware.RequestIDKey)

	vars := mux.Vars(r)
	idStr := vars["id"]
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		h.l.Error("invalid id format in request",
			zap.Error(err),
			zap.Any("request_id", reqID),
		)
		core_errors.WriteError(rw, http.StatusBadRequest, "id must be a number")
		return
	}

	var req updateDTO
	if err := request.DecodeJSONRequest(r, &req); err != nil {
		core_errors.WriteError(rw, http.StatusBadRequest, "invalid request")
		return
	}

	tourUpdate := domain.TournamentUpdate{
		Name:      req.Name,
		Game:      req.Game,
		PrizePool: req.PrizePool,
	}

	tour, err := h.tourService.UpdateTour(r.Context(), int64(idInt), tourUpdate)
	if err != nil {
		if errors.Is(err, core_errors.ErrNotFound) {
			core_errors.WriteError(rw, http.StatusNotFound, "tournament not found")
			return
		}

		h.l.Error("internal server error",
			zap.Error(err),
			zap.Any("request_id", reqID),
			zap.String("method", r.Method),
			zap.String("url", r.URL.String()),
		)
		
		core_errors.WriteError(rw, http.StatusInternalServerError, "internal server error")
		return
	}

	if err := response.EncodeJson(rw, tour, http.StatusOK); err != nil {
		h.l.Error("failed to encode/send json response",
			zap.Error(err),
			zap.Any("request_id", reqID),
		)
	}
}
