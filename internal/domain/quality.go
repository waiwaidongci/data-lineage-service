package domain

// QualityReport summarizes lineage health per dataset.
type QualityReport struct {
	TotalDatasets   int              `json:"total_datasets"`
	HealthyDatasets int              `json:"healthy_datasets"`
	Degraded        int              `json:"degraded_datasets"`
	OrphanDatasets  int              `json:"orphan_datasets"`
	Datasets        []DatasetQuality `json:"datasets"`
}

type DatasetQuality struct {
	DatasetID string `json:"dataset_id"`
	Name      string `json:"name"`
	Upstream  int    `json:"upstream_edges"`
	Downstream int   `json:"downstream_edges"`
	Orphan    bool   `json:"orphan"`
	Health    string `json:"health"`
}
