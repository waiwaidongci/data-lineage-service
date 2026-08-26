package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/example/data-lineage-service/internal/domain"
	"github.com/example/data-lineage-service/internal/infrastructure/clock"
	"github.com/example/data-lineage-service/internal/infrastructure/memory"
)

type failingListSnapshotsRepo struct {
	*memory.Repository
	err error
}

func (r *failingListSnapshotsRepo) ListSnapshots(context.Context) ([]domain.Snapshot, error) {
	return nil, r.err
}

type failingDeleteSnapshotRepo struct {
	*memory.Repository
	err error
}

func (r *failingDeleteSnapshotRepo) ListSnapshots(ctx context.Context) ([]domain.Snapshot, error) {
	now := time.Now()
	return []domain.Snapshot{{ID: "s1", Name: "s1", Version: 1, CreatedAt: now.Add(-2 * time.Hour)}}, nil
}

func (r *failingDeleteSnapshotRepo) DeleteSnapshot(context.Context, string) error {
	return r.err
}

func TestRetentionWrapsListSnapshotsError(t *testing.T) {
	svc := NewService(&failingListSnapshotsRepo{Repository: memory.NewRepository(), err: domain.ErrNotFound}, clock.Real{}, &clock.IDs{}, 8)
	_, err := svc.ApplyRetention(context.Background(), RetentionPolicy{Keep: 2})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected ErrNotFound in error chain, got %v", err)
	}
}

func TestRetentionWrapsDeleteSnapshotError(t *testing.T) {
	svc := NewService(&failingDeleteSnapshotRepo{Repository: memory.NewRepository(), err: domain.ErrConflict}, clock.Real{}, &clock.IDs{}, 8)
	_, err := svc.ApplyRetention(context.Background(), RetentionPolicy{Keep: 1, MaxAge: time.Hour})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected ErrConflict in error chain, got %v", err)
	}
}
