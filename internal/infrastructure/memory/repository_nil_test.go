package memory

import (
	"context"
	"testing"
	"time"

	"github.com/example/data-lineage-service/internal/domain"
)

func seedRepo(t *testing.T, r *Repository) {
	t.Helper()
	ctx := context.Background()
	now := time.Now()
	ns := domain.Namespace{ID: "ns", Name: "w", CreatedAt: now}
	if err := r.CreateNamespace(ctx, ns); err != nil {
		t.Fatal(err)
	}
	a := domain.Dataset{ID: "a", NamespaceID: "ns", Name: "a", Version: 1, CreatedAt: now, UpdatedAt: now}
	b := domain.Dataset{ID: "b", NamespaceID: "ns", Name: "b", Version: 1, CreatedAt: now, UpdatedAt: now}
	for _, d := range []domain.Dataset{a, b} {
		if err := r.CreateDataset(ctx, d); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNewRepositoryInitializesBatchMap(t *testing.T) {
	r := NewRepository()
	ctx := context.Background()
	now := time.Now()
	batch := domain.Batch{ID: "b1", IdempotencyKey: "k1", Status: domain.BatchPending, EdgeCount: 1, CreatedAt: now}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("CreateBatch panicked: %v", r)
		}
	}()
	if err := r.CreateBatch(ctx, batch, []domain.ImportEdge{{FromID: "a", FromType: domain.NodeDataset, ToID: "b", ToType: domain.NodeDataset}}); err != nil {
		t.Fatal(err)
	}
}

func TestNewRepositoryInitializesEdgeMap(t *testing.T) {
	r := NewRepository()
	seedRepo(t, r)
	ctx := context.Background()
	now := time.Now()
	batch := domain.Batch{ID: "b1", IdempotencyKey: "k1", Status: domain.BatchPending, EdgeCount: 1, CreatedAt: now}
	if err := r.CreateBatch(ctx, batch, []domain.ImportEdge{{FromID: "a", FromType: domain.NodeDataset, ToID: "b", ToType: domain.NodeDataset}}); err != nil {
		t.Fatal(err)
	}
	edge := domain.Edge{ID: "e1", FromID: "a", FromType: domain.NodeDataset, ToID: "b", ToType: domain.NodeDataset, CreatedAt: now}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("AcceptBatchEdges panicked: %v", r)
		}
	}()
	if _, _, err := r.AcceptBatchEdges(ctx, "b1", []domain.Edge{edge}); err != nil {
		t.Fatal(err)
	}
}

func TestNewRepositoryInitializesSnapshotMap(t *testing.T) {
	r := NewRepository()
	ctx := context.Background()
	now := time.Now()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("CreateSnapshot panicked: %v", r)
		}
	}()
	if err := r.CreateSnapshot(ctx, domain.Snapshot{ID: "s1", Name: "s1", Version: 1, EdgeCount: 1, CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
}
