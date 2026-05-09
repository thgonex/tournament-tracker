package core_http_middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
	core_errors "github.com/thgonex/tournament-tracker/internal/core/errors"
	core_logger "github.com/thgonex/tournament-tracker/internal/core/logger"
	"go.uber.org/zap"
)

type ctxKey string
const RequestIDKey ctxKey = "request_id"

type Middleware struct {
	l *core_logger.Logger
}

func NewMiddleware(l *core_logger.Logger) *Middleware {
	return &Middleware{
		l: l,
	}
}

func (m *Middleware) RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := uuid.New().String()
		w.Header().Set("X-Request-ID", id)

		ctx := context.WithValue(r.Context(), RequestIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *Middleware) Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		reqID := r.Context().Value(RequestIDKey)

		next.ServeHTTP(w, r)

		m.l.Info("HTTP Request",
			zap.Any("request_id", reqID),
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Duration("latency", time.Since(start)),
		)
	})
}

func (m *Middleware) Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				m.l.Error(
					"PANIC RECOVERED",
					zap.Any("error", err),
					zap.String("url", r.URL.Path),
				)
				core_errors.WriteError(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}