package application

import (
	"context"
	"errors"
	"testing"

	"github.com/example/data-lineage-service/internal/domain"
	"github.com/example/data-lineage-service/internal/infrastructure/clock"
	"github.com/example/data-lineage-service/internal/infrastructure/memory"
)

type failingEdgesRepo struct {
	*memory.Repository
	err error
}

func (r *failingEdgesRepo) ListEdges(context.Context) ([]domain.Edge, error) {
	return nil, r.err
}

type failingSnapshotRepo struct {
	*memory.Repository
	err error
}

func (r *failingSnapshotRepo) GetSnapshot(context.Context, string) (domain.Snapshot, error) {
	return domain.Snapshot{}, r.err
}

func TestFilterEdgesWrapsListError(t *testing.T) {
	svc := NewService(&failingEdgesRepo{Repository: memory.NewRepository(), err: domain.ErrConflict}, clock.Real{}, &clock.IDs{}, 8)
	_, _, err := svc.FilterEdges(context.Background(), EdgeFilter{Limit: 10})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestValidateSnapshotWrapsSnapshotError(t *testing.T) {
	svc := NewService(&failingSnapshotRepo{Repository: memory.NewRepository(), err: domain.ErrNotFound}, clock.Real{}, &clock.IDs{}, 8)
	_, _, err := svc.ValidateSnapshot(context.Background(), "missing")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
