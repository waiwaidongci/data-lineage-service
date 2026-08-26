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

// statusWriter captures the HTTP status code so the middleware can log it.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (sw *statusWriter) WriteHeader(code int) {
	sw.status = code
	sw.ResponseWriter.WriteHeader(code)
}

// errorCategory maps a domain sentinel error to a short label for structured logs.
func errorCategory(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, domain.ErrInvalidInput):
		return "invalid_input"
	case errors.Is(err, domain.ErrNotFound):
		return "not_found"
	case errors.Is(err, domain.ErrAlreadyExists), errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrIdempotency):
		return "conflict"
	case errors.Is(err, domain.ErrInvalidState):
		return "invalid_state"
	case errors.Is(err, domain.ErrDepthExceeded):
		return "depth_exceeded"
	case errors.Is(err, domain.ErrBatchFailed):
		return "batch_failed"
	default:
		return "internal_error"
	}
}

// statusCategory maps an HTTP status code to a short error category label
// for structured logging when the actual error is not available at the
// middleware layer.
func statusCategory(status int) string {
	switch {
	case status == 0:
		return ""
	case status >= 500:
		return "internal_error"
	case status == 422:
		return "batch_failed"
	case status == 409:
		return "conflict"
	case status == 404:
		return "not_found"
	case status == 400:
		return "invalid_input"
	default:
		return ""
	}
}

func RequestID(r *http.Request) string {
	if x, ok := r.Context().Value(requestIDKey).(string); ok {
		return x
	}
	return ""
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
		started := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		defer func() {
			if v := recover(); v != nil {
				reg.Error()
				log.Error("panic recovered", "request_id", id, "panic", v, "stack", string(debug.Stack()))
				writeError(w, fmt.Errorf("panic: %v", v))
				return
			}
			log.Info("http request", "request_id", id, "method", r.Method, "path", r.URL.Path, "status", sw.status, "error_category", statusCategory(sw.status), "duration_ms", time.Since(started).Milliseconds())
		}()
		next.ServeHTTP(sw, r.WithContext(ctx))
	})
}
