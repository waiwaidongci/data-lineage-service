package domain

import "fmt"

// PathNode is a single hop position in an ordered lineage path.
type PathNode struct {
	ID   string   `json:"id"`
	Type NodeType `json:"type"`
	Name string   `json:"name"`
}

// LineagePath is one ordered chain from a root node to a reachable endpoint.
type LineagePath struct {
	RootID     string     `json:"root_id"`
	Direction  Direction  `json:"direction"`
	Nodes      []PathNode `json:"nodes"`
	Hops       int        `json:"hops"`
	Confidence float64    `json:"confidence,omitempty"`
}

// PathQuery constrains a lineage path enumeration.
type PathQuery struct {
	RootID    string
	Direction Direction
	Depth     int
	Limit     int
}

// NormalizePathQuery applies the same bounds as HTTP layer defaults.
func NormalizePathQuery(q PathQuery) PathQuery {
	if q.Depth < 1 || q.Depth > 25 {
		q.Depth = 5
	}
	if q.Limit < 1 || q.Limit > 1000 {
		q.Limit = 100
	}
	return q
}

func (p LineagePath) Validate() error {
	if len(p.Nodes) == 0 {
		return fmt.Errorf("%w: path has no nodes", ErrInvalidInput)
	}
	if p.Hops < 0 {
		return fmt.Errorf("%w: negative hop count", ErrInvalidInput)
	}
	if p.Confidence < 0 || p.Confidence > 1 {
		return fmt.Errorf("%w: path confidence must be between 0 and 1", ErrInvalidInput)
	}
	return nil
}

// DetachedNodes returns an independent copy of the path nodes so callers can
// mutate the result without changing this path.
func (p LineagePath) DetachedNodes() []PathNode {
	out := make([]PathNode, len(p.Nodes))
	copy(out, p.Nodes)
	return out
}

// Clone returns a deep copy of the path.
func (p LineagePath) Clone() LineagePath {
	p.Nodes = p.DetachedNodes()
	return p
}
