package application

import (
	"context"
	"fmt"
	"strings"

	"github.com/example/data-lineage-service/internal/domain"
)

type EdgeFilter struct {
	Source  string
	Version string
	FromID  string
	ToID    string
	Limit   int
	Offset  int
}

func (s *Service) FilterEdges(ctx context.Context, filter EdgeFilter) ([]domain.Edge, bool, error) {
	if filter.Limit <= 0 {
		filter.Limit = 100
	}
	if filter.Limit > 500 {
		filter.Limit = 500
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	edges, err := s.repo.ListEdges(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("filter edges: %w", err)
	}
	filtered := make([]domain.Edge, 0, len(edges))
	for _, edge := range edges {
		if filter.Source != "" && !strings.EqualFold(edge.Source, filter.Source) {
			continue
		}
		if filter.Version != "" && edge.Version != filter.Version {
			continue
		}
		if filter.FromID != "" && edge.FromID != filter.FromID {
			continue
		}
		if filter.ToID != "" && edge.ToID != filter.ToID {
			continue
		}
		filtered = append(filtered, edge)
	}
	if filter.Offset >= len(filtered) {
		return []domain.Edge{}, false, nil
	}
	end := filter.Offset + filter.Limit
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[filter.Offset:end], end < len(filtered), nil
}

func (s *Service) ValidateSnapshot(ctx context.Context, snapshotID string) (bool, []string, error) {
	snapshot, err := s.repo.GetSnapshot(ctx, snapshotID)
	if err != nil {
		return false, nil, fmt.Errorf("load snapshot: %w", err)
	}
	g, err := s.BuildGraph(ctx)
	if err != nil {
		return false, nil, err
	}
	issues := make([]string, 0)
	if snapshot.EdgeCount != g.Summary().EdgeCount {
		issues = append(issues, fmt.Sprintf("snapshot has %d edges but current graph has %d", snapshot.EdgeCount, g.Summary().EdgeCount))
	}
	for _, cycle := range g.Cycles() {
		issues = append(issues, fmt.Sprintf("cycle detected involving %s", strings.Join(cycle.Nodes, ",")))
	}
	return len(issues) == 0, issues, nil
}
