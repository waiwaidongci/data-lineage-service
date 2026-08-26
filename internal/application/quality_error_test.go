package application

import (
	"context"
	"errors"
	"testing"

	"github.com/example/data-lineage-service/internal/domain"
	"github.com/example/data-lineage-service/internal/infrastructure/clock"
	"github.com/example/data-lineage-service/internal/infrastructure/memory"
)

type failingGraphRepo struct {
	*memory.Repository
	err error
}

func (r *failingGraphRepo) GraphObjects(context.Context) ([]domain.Namespace, []domain.Dataset, []domain.Field, []domain.Job, []domain.Edge, error) {
	return nil, nil, nil, nil, nil, r.err
}

type failingEdgesRepo struct {
	*memory.Repository
	err error
}

func (r *failingEdgesRepo) ListEdges(context.Context) ([]domain.Edge, error) {
	return nil, r.err
}

func TestQualityWrapsGraphErrorSentinel(t *testing.T) {
	ids := &clock.IDs{}
	svc := NewService(&failingGraphRepo{Repository: memory.NewRepository(), err: domain.ErrNotFound}, clock.Real{}, ids, 8)
	_, err := svc.LineageQuality(context.Background())
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound in error chain, got %v", err)
	}
}

func TestQualityWrapsListEdgesErrorSentinel(t *testing.T) {
	ids := &clock.IDs{}
	svc := NewService(&failingEdgesRepo{Repository: memory.NewRepository(), err: domain.ErrConflict}, clock.Real{}, ids, 8)
	_, err := svc.LineageQuality(context.Background())
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected ErrConflict in error chain, got %v", err)
	}
}
