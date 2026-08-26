package domain

import "testing"

func TestQualityReportCountersAlwaysInitialized(t *testing.T) {
	report := QualityReport{Datasets: []DatasetQuality{{DatasetID: "a", Health: "healthy"}}}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("CountHealth panicked: %v", r)
		}
	}()
	counts := report.CountHealth()
	if counts["healthy"] != 1 {
		t.Fatalf("expected healthy count 1, got %d", counts["healthy"])
	}
}

func TestQualityReportOrphanBranchInitializesMap(t *testing.T) {
	report := QualityReport{Datasets: []DatasetQuality{{DatasetID: "a", Orphan: true}}}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("GroupOrphans panicked: %v", r)
		}
	}()
	groups := report.GroupOrphans()
	if len(groups["orphan"]) != 1 {
		t.Fatalf("expected 1 orphan group entry, got %d", len(groups["orphan"]))
	}
}

func TestQualityReportDegradedBranchInitializesMap(t *testing.T) {
	report := QualityReport{Datasets: []DatasetQuality{{DatasetID: "a", Health: "degraded"}}}
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("IndexByID panicked: %v", r)
		}
	}()
	byID := report.IndexByID()
	if byID["a"].DatasetID != "a" {
		t.Fatalf("expected index entry for dataset a, got %v", byID["a"])
	}
}
