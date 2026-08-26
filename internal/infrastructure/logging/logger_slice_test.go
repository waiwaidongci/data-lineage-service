package logging

import "testing"

func TestLevelNamesIndependentCopy(t *testing.T) {
	a := LevelNames()
	a[0] = "mutated"
	b := LevelNames()
	if b[0] == "mutated" {
		t.Fatal("LevelNames returned the shared slice")
	}
}

func TestLevelLabelsIndependentCopy(t *testing.T) {
	a := LevelLabels()
	a[0] = "mutated"
	b := LevelLabels()
	if b[0] == "mutated" {
		t.Fatal("LevelLabels returned the shared slice")
	}
}
