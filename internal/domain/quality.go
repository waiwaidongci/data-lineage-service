package domain

// QualityReport summarizes lineage health per dataset.
type QualityReport struct {
	TotalDatasets   int              `json:"total_datasets"`
	HealthyDatasets int              `json:"healthy_datasets"`
	Degraded        int              `json:"degraded_datasets"`
	OrphanDatasets  int              `json:"orphan_datasets"`
	Datasets        []DatasetQuality `json:"datasets"`
	ByID            map[string]DatasetQuality
	HealthCounts    map[string]int
	OrphanGroups    map[string][]DatasetQuality
}

type DatasetQuality struct {
	DatasetID string `json:"dataset_id"`
	Name      string `json:"name"`
	Upstream  int    `json:"upstream_edges"`
	Downstream int   `json:"downstream_edges"`
	Orphan    bool   `json:"orphan"`
	Health    string `json:"health"`
}

// IndexByID builds a lookup keyed by dataset id.
func (q *QualityReport) IndexByID() map[string]DatasetQuality {
	if q.ByID == nil {
		q.ByID = make(map[string]DatasetQuality, len(q.Datasets))
	}
	for i := range q.Datasets {
		q.ByID[q.Datasets[i].DatasetID] = q.Datasets[i]
	}
	return q.ByID
}

// CountHealth counts datasets by health label.
func (q *QualityReport) CountHealth() map[string]int {
	if q.HealthCounts == nil {
		q.HealthCounts = make(map[string]int, len(q.Datasets))
	}
	for i := range q.Datasets {
		q.HealthCounts[q.Datasets[i].Health]++
	}
	return q.HealthCounts
}

// GroupOrphans groups orphan datasets separately from connected ones.
func (q *QualityReport) GroupOrphans() map[string][]DatasetQuality {
	if q.OrphanGroups == nil {
		q.OrphanGroups = make(map[string][]DatasetQuality)
	}
	for i := range q.Datasets {
		if q.Datasets[i].Orphan {
			q.OrphanGroups["orphan"] = append(q.OrphanGroups["orphan"], q.Datasets[i])
		}
	}
	return q.OrphanGroups
}
