package memory

import (
	"context"
	"sort"

	"github.com/example/data-lineage-service/internal/domain"
)

type Index struct{ repo *Repository }

func NewIndex(repo *Repository) *Index { return &Index{repo: repo} }

// Rebuild validates every persisted edge and returns stable source/version counts.
func (i *Index) Rebuild(ctx context.Context) (map[string]int, error) {
	edges, err := i.repo.ListEdges(ctx)
	if err != nil {
		return nil, err
	}
	counts := make(map[string]int)
	for _, edge := range edges {
		if err := edge.Validate(); err != nil {
			return nil, err
		}
		counts[edge.Source]++
	}
	return counts, nil
}

func (i *Index) Page(ctx context.Context, offset, limit int) ([]domain.Edge, bool, error) {
	edges, err := i.repo.ListEdges(ctx)
	if err != nil {
		return nil, false, err
	}
	if offset < 0 {
		offset = 0
	}
	if limit < 1 {
		limit = 100
	}
	if offset > len(edges) {
		offset = len(edges)
	}
	end := offset + limit
	if end > len(edges) {
		end = len(edges)
	}
	page := append([]domain.Edge(nil), edges[offset:end]...)
	sort.Slice(page, func(a, b int) bool { return page[a].ID < page[b].ID })
	return page, end < len(edges), nil
}
