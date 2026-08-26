package application

import (
	"context"
	"testing"

	"github.com/example/data-lineage-service/internal/domain"
	"github.com/example/data-lineage-service/internal/infrastructure/clock"
	"github.com/example/data-lineage-service/internal/infrastructure/memory"
)

func newSliceFixture(t *testing.T) (*Service, string) {
	t.Helper()
	repo := memory.NewRepository()
	ids := &clock.IDs{}
	ctx := context.Background()
	now := clock.Real{}.Now()
	ns := domain.Namespace{ID: ids.NewID("ns"), Name: "warehouse", CreatedAt: now}
	if err := repo.CreateNamespace(ctx, ns); err != nil {
		t.Fatal(err)
	}
	datasets := []domain.Dataset{}
	for _, name := range []string{"a", "b", "c"} {
		ds := domain.Dataset{ID: ids.NewID("ds"), NamespaceID: ns.ID, Name: name, Version: 1, CreatedAt: now, UpdatedAt: now}
		if err := repo.CreateDataset(ctx, ds); err != nil {
			t.Fatal(err)
		}
		datasets = append(datasets, ds)
	}
	edges := []domain.ImportEdge{
		{FromID: datasets[0].ID, FromType: domain.NodeDataset, ToID: datasets[1].ID, ToType: domain.NodeDataset, Source: "catalog", Version: "v1"},
		{FromID: datasets[1].ID, FromType: domain.NodeDataset, ToID: datasets[2].ID, ToType: domain.NodeDataset, Source: "catalog", Version: "v1"},
	}
	batch := domain.Batch{ID: ids.NewID("batch"), IdempotencyKey: ids.NewID("key"), Status: domain.BatchPending, EdgeCount: len(edges), CreatedAt: now}
	if err := repo.CreateBatch(ctx, batch, edges); err != nil {
		t.Fatal(err)
	}
	converted := make([]domain.Edge, 0, len(edges))
	for i, e := range edges {
		converted = append(converted, domain.Edge{ID: batch.ID + "-edge-" + string(rune('0'+i)), FromID: e.FromID, FromType: e.FromType, ToID: e.ToID, ToType: e.ToType, Source: e.Source, Version: e.Version, CreatedAt: now})
	}
	if _, _, err := repo.AcceptBatchEdges(ctx, batch.ID, converted); err != nil {
		t.Fatal(err)
	}
	return NewService(repo, clock.Real{}, ids, 8), datasets[0].ID
}

func TestCloneSeenReturnsIndependentMap(t *testing.T) {
	seen := map[string]bool{"a": true}
	cloned := cloneSeen(seen)
	cloned["b"] = true
	if seen["b"] {
		t.Fatal("cloneSeen returned the same map; mutation leaked into original")
	}
}

func TestLineagePathsReturnsIndependentPaths(t *testing.T) {
	svc, root := newSliceFixture(t)
	paths, err := svc.LineagePaths(context.Background(), domain.PathQuery{RootID: root, Direction: domain.DirectionDownstream, Depth: 5, Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	var p0, p1 *domain.LineagePath
	for i := range paths {
		if paths[i].Hops == 0 {
			p0 = &paths[i]
		}
		if paths[i].Hops == 1 {
			p1 = &paths[i]
		}
	}
	if p0 == nil || p1 == nil {
		t.Fatalf("expected hops 0 and 1 paths, got %d paths", len(paths))
	}
	p0.Nodes[0].Name = "mutated"
	if p1.Nodes[0].Name == "mutated" {
		t.Fatal("paths share the same node backing array")
	}
}
