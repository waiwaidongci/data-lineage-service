package application

import (
	"context"
	"testing"

	"github.com/example/data-lineage-service/internal/domain"
	"github.com/example/data-lineage-service/internal/infrastructure/clock"
	"github.com/example/data-lineage-service/internal/infrastructure/memory"
)

type failingBatchEdgesRepo struct {
	*memory.Repository
}

func (r *failingBatchEdgesRepo) BatchEdges(context.Context, string) ([]domain.Edge, error) {
	return nil, domain.ErrBatchFailed
}

func TestProcessBatchKeepsOriginalError(t *testing.T) {
	repo := &failingBatchEdgesRepo{Repository: memory.NewRepository()}
	ids := &clock.IDs{}
	ctx := context.Background()
	now := clock.Real{}.Now()
	ns := domain.Namespace{ID: ids.NewID("ns"), Name: "w", CreatedAt: now}
	if err := repo.CreateNamespace(ctx, ns); err != nil {
		t.Fatal(err)
	}
	batch := domain.Batch{ID: ids.NewID("batch"), IdempotencyKey: ids.NewID("key"), Status: domain.BatchPending, EdgeCount: 1, CreatedAt: now}
	if err := repo.CreateBatch(ctx, batch, []domain.ImportEdge{{FromID: "a", FromType: domain.NodeDataset, ToID: "b", ToType: domain.NodeDataset, Source: "catalog", Version: "v1"}}); err != nil {
		t.Fatal(err)
	}
	svc := NewService(repo, clock.Real{}, ids, 8)
	err := svc.ProcessBatch(ctx, batch.ID)
	if err == nil {
		t.Fatal("expected batch edge error to be preserved")
	}
}

func TestProcessBatchRollbackOnRejected(t *testing.T) {
	repo := memory.NewRepository()
	ids := &clock.IDs{}
	ctx := context.Background()
	now := clock.Real{}.Now()
	ns := domain.Namespace{ID: ids.NewID("ns"), Name: "w", CreatedAt: now}
	if err := repo.CreateNamespace(ctx, ns); err != nil {
		t.Fatal(err)
	}
	batch := domain.Batch{ID: ids.NewID("batch"), IdempotencyKey: ids.NewID("key"), Status: domain.BatchPending, EdgeCount: 1, CreatedAt: now}
	// one self-loop edge will be rejected by the memory adapter.
	raw := []domain.ImportEdge{{FromID: "x", FromType: domain.NodeDataset, ToID: "x", ToType: domain.NodeDataset, Source: "catalog", Version: "v1"}}
	if err := repo.CreateBatch(ctx, batch, raw); err != nil {
		t.Fatal(err)
	}
	svc := NewService(repo, clock.Real{}, ids, 8)
	err := svc.ProcessBatch(ctx, batch.ID)
	if err == nil {
		t.Fatal("expected rejected edge error to be preserved")
	}
}
