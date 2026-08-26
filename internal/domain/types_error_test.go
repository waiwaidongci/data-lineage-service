package domain

import (
	"errors"
	"testing"
)

func TestEdgeValidateWrapsSelfEdgeError(t *testing.T) {
	edge := Edge{ID: "e1", FromID: "a", FromType: NodeDataset, ToID: "a", ToType: NodeDataset}
	err := edge.Validate()
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict in error chain, got %v", err)
	}
}

func TestEdgeValidateWrapsConfidenceError(t *testing.T) {
	edge := Edge{ID: "e1", FromID: "a", FromType: NodeDataset, ToID: "b", ToType: NodeDataset, Confidence: 2}
	err := edge.Validate()
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput in error chain, got %v", err)
	}
}
