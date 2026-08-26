package httpadapter

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/example/data-lineage-service/internal/domain"
	"github.com/example/data-lineage-service/internal/infrastructure/metrics"
)

type contextKey string

const requestIDKey contextKey = "lineage.request_id"

func RequestID(r *http.Request) string {
	if x, ok := r.Context().Value(requestIDKey).(string); ok {
		return x
	}
	return ""
}

// statusRecorder captures the HTTP status code so middleware can log it.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func Middleware(next http.Handler, log *slog.Logger, reg *metrics.Registry, ids func() string, timeout time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reg.Request()
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = ids()
		}
		ctx, cancel := context.WithTimeout(context.WithValue(r.Context(), requestIDKey, id), timeout)
		defer cancel()
		w.Header().Set("X-Request-ID", id)
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		started := time.Now()
		defer func() {
			if v := recover(); v != nil {
				reg.Error()
				log.Error("panic recovered", "request_id", id, "panic", v, "stack", string(debug.Stack()))
				writeError(w, fmt.Errorf("panic: %v", v))
				return
			}
			if rec.status >= 500 {
				log.Error("http error", "request_id", id, "method", r.Method, "path", r.URL.Path, "status", rec.status, "duration_ms", time.Since(started).Milliseconds())
			} else if rec.status >= 400 {
				log.Warn("http client error", "request_id", id, "method", r.Method, "path", r.URL.Path, "status", rec.status, "duration_ms", time.Since(started).Milliseconds())
			} else {
				log.Info("http request", "request_id", id, "method", r.Method, "path", r.URL.Path, "status", rec.status, "duration_ms", time.Since(started).Milliseconds())
			}
		}()
		next.ServeHTTP(rec, r.WithContext(ctx))
	})
}

// isClientError returns true when the error is a known domain/data error,
// as opposed to an unexpected system failure.
func isClientError(err error) bool {
	return errors.Is(err, domain.ErrInvalidInput) ||
		errors.Is(err, domain.ErrNotFound) ||
		errors.Is(err, domain.ErrAlreadyExists) ||
		errors.Is(err, domain.ErrConflict) ||
		errors.Is(err, domain.ErrIdempotency) ||
		errors.Is(err, domain.ErrDepthExceeded) ||
		errors.Is(err, domain.ErrBatchFailed) ||
		errors.Is(err, domain.ErrInvalidState)
}
