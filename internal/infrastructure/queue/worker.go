package queue

import (
	"context"
	"log/slog"
	"time"

	"github.com/example/data-lineage-service/internal/application"
	"github.com/example/data-lineage-service/internal/infrastructure/metrics"
)

type Worker struct {
	service *application.Service
	log     *slog.Logger
	metrics *metrics.Registry
}

func NewWorker(s *application.Service, l *slog.Logger, m *metrics.Registry) *Worker {
	return &Worker{service: s, log: l, metrics: m}
}
func (w *Worker) Run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case id := <-w.service.Queue():
			w.process(ctx, id)
		}
	}
}
func (w *Worker) process(ctx context.Context, id string) {
	child, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	if e := w.service.ProcessBatch(child, id); e != nil {
		w.log.Error("lineage batch failed", "batch_id", id, "error", e)
	} else {
		w.log.Info("lineage batch indexed", "batch_id", id)
	}
}
