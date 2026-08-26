package metrics

import "testing"

func TestMetricNamesIndependentCopy(t *testing.T) {
	a := MetricNames()
	a[0] = "mutated"
	b := MetricNames()
	if b[0] == "mutated" {
		t.Fatal("MetricNames returned the shared slice")
	}
}

func TestMetricLabelsIndependentCopy(t *testing.T) {
	a := MetricLabels()
	a[0] = "mutated"
	b := MetricLabels()
	if b[0] == "mutated" {
		t.Fatal("MetricLabels returned the shared slice")
	}
}
