package application

import (
	"context"
	"fmt"
	"sort"

	"github.com/example/data-lineage-service/internal/domain"
)

// LineageQuality builds a per-dataset health report from graph connectivity.
func (s *Service) LineageQuality(ctx context.Context) (domain.QualityReport, error) {
	g, err := s.BuildGraph(ctx)
	if err != nil {
		return domain.QualityReport{}, fmt.Errorf("build graph: %v", err)
	}
	edges, err := s.repo.ListEdges(ctx)
	if err != nil {
		return domain.QualityReport{}, fmt.Errorf("list edges: %v", err)
	}
	upstream := make(map[string]int)
	downstream := make(map[string]int)
	for _, edge := range edges {
		downstream[edge.FromID]++
		upstream[edge.ToID]++
	}
	report := domain.QualityReport{}
	for _, node := range g.Nodes() {
		if node.Type != domain.NodeDataset {
			continue
		}
		quality := domain.DatasetQuality{
			DatasetID: node.ID,
			Name:      node.Name,
			Upstream:  upstream[node.ID],
			Downstream: downstream[node.ID],
		}
		quality.Orphan = quality.Upstream == 0 && quality.Downstream == 0
		switch {
		case quality.Orphan:
			quality.Health = "orphan"
		case quality.Upstream == 0 || quality.Downstream == 0:
			quality.Health = "degraded"
		default:
			quality.Health = "healthy"
		}
		report.TotalDatasets++
		switch quality.Health {
		case "healthy":
			report.HealthyDatasets++
		case "orphan":
			report.OrphanDatasets++
		default:
			report.Degraded++
		}
		report.Datasets = append(report.Datasets, quality)
	}
	sort.Slice(report.Datasets, func(i, j int) bool { return report.Datasets[i].Name < report.Datasets[j].Name })
	return report, nil
}
