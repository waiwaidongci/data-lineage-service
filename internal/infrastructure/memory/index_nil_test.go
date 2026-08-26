package memory

import (
	"context"
	"testing"
	"time"

	"github.com/example/data-lineage-service/internal/domain"
)

func TestIndexRebuildInitializesCounts(t *testing.T) {
	r := NewRepository()
	seedRepo(t, r)
	ctx := context.Background()
	now := time.Now()
	batch := domain.Batch{ID: "b1", IdempotencyKey: "k1", Status: domain.BatchPending, EdgeCount: 1, CreatedAt: now}
	if err := r.CreateBatch(ctx, batch, []domain.ImportEdge{{FromID: "a", FromType: domain.NodeDataset, ToID: "b", ToType: domain.NodeDataset}}); err != nil {
		t.Fatal(err)
	}
	edge := domain.Edge{ID: "e1", FromID: "a", FromType: domain.NodeDataset, ToID: "b", ToType: domain.NodeDataset, Source: "catalog", Version: "v1", CreatedAt: now}
	if _, _, err := r.AcceptBatchEdges(ctx, "b1", []domain.Edge{edge}); err != nil {
		t.Fatal(err)
	}
	idx := NewIndex(r)
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Rebuild panicked: %v", r)
		}
	}()
	if _, err := idx.Rebuild(ctx); err != nil {
		t.Fatal(err)
	}
}
