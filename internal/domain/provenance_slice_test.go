package domain

import "testing"

func TestLineagePathDetachedNodesIndependent(t *testing.T) {
	path := LineagePath{Nodes: []PathNode{{ID: "a", Name: "raw"}}}
	nodes := path.DetachedNodes()
	nodes[0].Name = "mutated"
	if path.Nodes[0].Name == "mutated" {
		t.Fatal("DetachedNodes returned the same slice; mutation leaked into path")
	}
}

func TestLineagePathCloneIndependent(t *testing.T) {
	path := LineagePath{RootID: "r", Nodes: []PathNode{{ID: "a", Name: "raw"}}}
	cloned := path.Clone()
	cloned.Nodes[0].Name = "mutated"
	if path.Nodes[0].Name == "mutated" {
		t.Fatal("Clone returned a shallow copy; mutation leaked into original")
	}
}
