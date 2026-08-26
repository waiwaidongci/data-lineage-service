package httpadapter

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/example/data-lineage-service/internal/infrastructure/metrics"
)

type contextKey string

const requestIDKey contextKey = "lineage.request_id"

var requestIDPrefixes = []string{"req", "job", "snap"}

func RequestIDPrefixes() []string { return append([]string{}, requestIDPrefixes...) }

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
		defer func() {
			if v := recover(); v != nil {
				reg.Error()
				log.Error("panic recovered", "request_id", id, "panic", v, "stack", string(debug.Stack()))
				writeError(w, fmt.Errorf("panic: %v", v))
			}
			log.Info("http request", "request_id", id, "method", r.Method, "path", r.URL.Path, "duration_ms", time.Since(started).Milliseconds())
		}()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RequestIDPrefixesFirst(n int) []string { return append([]string{}, requestIDPrefixes[:n]...) }
