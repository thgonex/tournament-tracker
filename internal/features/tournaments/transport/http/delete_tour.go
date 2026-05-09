package tournaments_http_transport

import (
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	core_errors "github.com/thgonex/tournament-tracker/internal/core/errors"
	core_http_middleware "github.com/thgonex/tournament-tracker/internal/core/transport/http/middleware"
	"go.uber.org/zap"
)

func (h TourHTTPHandler) DeleteTour(rw http.ResponseWriter, r *http.Request) {
	reqID := r.Context().Value(core_http_middleware.RequestIDKey)

	vars := mux.Vars(r)
	idStr := vars["id"]
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		h.l.Warn("invalid id format in request",
			zap.String("id_received", idStr),
			zap.Any("request_id", reqID),
		)	
		core_errors.WriteError(rw, http.StatusBadRequest, "id must be a number")
		return
	}

	if err := h.tourService.DeleteTour(r.Context(), int64(idInt)); err != nil {
		h.l.Error("failed to delete tournament",
			zap.Error(err),
			zap.Any("request_id", reqID),
			zap.String("method", r.Method),
			zap.String("url", r.URL.String()),
		)
		core_errors.WriteError(rw, http.StatusInternalServerError, "internal server error")
		return
	}

	rw.WriteHeader(http.StatusNoContent)
}