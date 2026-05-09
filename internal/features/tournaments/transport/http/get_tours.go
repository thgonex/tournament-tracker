package tournaments_http_transport

import (
	"net/http"

	core_errors "github.com/thgonex/tournament-tracker/internal/core/errors"
	core_http_middleware "github.com/thgonex/tournament-tracker/internal/core/transport/http/middleware"
	"github.com/thgonex/tournament-tracker/internal/core/transport/http/response"
	"go.uber.org/zap"
)

func (h TourHTTPHandler) GetTours(rw http.ResponseWriter, r *http.Request) {
	reqID := r.Context().Value(core_http_middleware.RequestIDKey)

	tours, err := h.tourService.GetTours(r.Context())
	if err != nil {
		h.l.Error("failed to get tournaments",
			zap.Error(err),
			zap.Any("request_id", reqID),
			zap.String("method", r.Method),
			zap.String("url", r.URL.String()),
		)
		core_errors.WriteError(rw, http.StatusInternalServerError, "internal server error")
		return
	}

	if err := response.EncodeJson(rw, &tours, 200); err != nil {
		h.l.Error("failed to encode/send json response",
			zap.Error(err),
			zap.Any("request_id", reqID),
		)
		return
	}
}