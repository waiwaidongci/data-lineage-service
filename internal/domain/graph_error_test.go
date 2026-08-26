package domain

import (
	"errors"
	"testing"
	"time"
)

func TestNewGraphWrapsUnknownNodeError(t *testing.T) {
	ns := Namespace{ID: "ns", Name: "w", CreatedAt: time.Now()}
	a := Dataset{ID: "a", NamespaceID: "ns", Name: "a"}
	edges := []Edge{{ID: "e1", FromID: "a", FromType: NodeDataset, ToID: "missing", ToType: NodeDataset}}
	_, err := NewGraph([]Namespace{ns}, []Dataset{a}, nil, nil, edges)
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestTraverseWrapsRootNotFoundError(t *testing.T) {
	ns := Namespace{ID: "ns", Name: "w", CreatedAt: time.Now()}
	a := Dataset{ID: "a", NamespaceID: "ns", Name: "a"}
	g, err := NewGraph([]Namespace{ns}, []Dataset{a}, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = g.Traverse(ImpactOptions{RootID: "missing", Direction: DirectionDownstream, Depth: 5})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
