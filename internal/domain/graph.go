package domain

import (
	"fmt"
	"sort"
)

// Graph is an immutable analysis view assembled from repository data.
// Keeping algorithms in the domain makes them usable by HTTP and worker adapters.
type Graph struct {
	nodes map[string]NodeView
	edges []Edge
	out   map[string][]Edge
	in    map[string][]Edge
}

type GraphSummary struct {
	NodeCount      int            `json:"node_count"`
	EdgeCount      int            `json:"edge_count"`
	DatasetCount   int            `json:"dataset_count"`
	FieldCount     int            `json:"field_count"`
	JobCount       int            `json:"job_count"`
	OrphanCount    int            `json:"orphan_count"`
	CycleCount     int            `json:"cycle_count"`
	ComponentCount int            `json:"component_count"`
	EdgesBySource  map[string]int `json:"edges_by_source"`
	EdgesByVersion map[string]int `json:"edges_by_version"`
}

type Cycle struct {
	Nodes []string `json:"nodes"`
	Size  int      `json:"size"`
}

type Component struct {
	ID    int        `json:"id"`
	Nodes []NodeView `json:"nodes"`
	Edges int        `json:"edges"`
}

type Topology struct {
	Layers    [][]NodeView `json:"layers"`
	Cyclic    []string     `json:"cyclic_nodes"`
	Processed int          `json:"processed"`
}

func NewGraph(namespaces []Namespace, datasets []Dataset, fields []Field, jobs []Job, edges []Edge) (*Graph, error) {
	g := &Graph{nodes: make(map[string]NodeView), edges: append([]Edge(nil), edges...), out: make(map[string][]Edge), in: make(map[string][]Edge)}
	namespaceNames := make(map[string]string, len(namespaces))
	for _, n := range namespaces {
		namespaceNames[n.ID] = n.Name
	}
	for _, d := range datasets {
		name := d.Name
		if ns := namespaceNames[d.NamespaceID]; ns != "" {
			name = ns + "." + name
		}
		if err := g.addNode(NodeView{ID: d.ID, Type: NodeDataset, Name: name}); err != nil {
			return nil, err
		}
	}
	for _, f := range fields {
		name := f.Name
		if parent, ok := g.nodes[f.DatasetID]; ok {
			name = parent.Name + "." + name
		}
		if err := g.addNode(NodeView{ID: f.ID, Type: NodeField, Name: name}); err != nil {
			return nil, err
		}
	}
	for _, j := range jobs {
		if err := g.addNode(NodeView{ID: j.ID, Type: NodeJob, Name: j.Name}); err != nil {
			return nil, err
		}
	}
	for _, e := range edges {
		from, fromOK := g.nodes[e.FromID]
		to, toOK := g.nodes[e.ToID]
		if !fromOK || !toOK {
			return nil, fmt.Errorf("%w: edge %s references unknown node", ErrInvalidState, e.ID)
		}
		if from.Type != e.FromType || to.Type != e.ToType {
			return nil, fmt.Errorf("%w: edge %s node type mismatch", ErrInvalidState, e.ID)
		}
		g.out[e.FromID] = append(g.out[e.FromID], e)
		g.in[e.ToID] = append(g.in[e.ToID], e)
	}
	for id, node := range g.nodes {
		node.Parents = len(g.in[id])
		node.Children = len(g.out[id])
		g.nodes[id] = node
	}
	return g, nil
}

func (g *Graph) addNode(node NodeView) error {
	if node.ID == "" || !node.Type.Valid() {
		return fmt.Errorf("%w: malformed graph node", ErrInvalidInput)
	}
	if old, ok := g.nodes[node.ID]; ok {
		return fmt.Errorf("%w: node %s occurs as %s and %s", ErrConflict, node.ID, old.Type, node.Type)
	}
	g.nodes[node.ID] = node
	return nil
}

func (g *Graph) Node(id string) (NodeView, bool) {
	node, ok := g.nodes[id]
	return node, ok
}

func (g *Graph) Nodes() []NodeView {
	out := make([]NodeView, 0, len(g.nodes))
	for _, node := range g.nodes {
		out = append(out, node)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Type == out[j].Type {
			return out[i].Name < out[j].Name
		}
		return out[i].Type < out[j].Type
	})
	return out
}

func (g *Graph) Orphans() []NodeView {
	orphans := make([]NodeView, 0)
	for id, node := range g.nodes {
		if len(g.in[id]) == 0 && len(g.out[id]) == 0 {
			orphans = append(orphans, node)
		}
	}
	sort.Slice(orphans, func(i, j int) bool { return orphans[i].Name < orphans[j].Name })
	return orphans
}

func (g *Graph) Traverse(options ImpactOptions) (TraversalResult, error) {
	if _, ok := g.nodes[options.RootID]; !ok {
		return TraversalResult{}, fmt.Errorf("%w: root node %s", ErrNotFound, options.RootID)
	}
	if !options.Direction.Valid() {
		return TraversalResult{}, fmt.Errorf("%w: invalid direction", ErrInvalidInput)
	}
	if options.Depth < 1 || options.Depth > 25 {
		return TraversalResult{}, fmt.Errorf("%w: depth must be 1..25", ErrDepthExceeded)
	}
	if options.Page < 1 {
		options.Page = 1
	}
	if options.PageSize < 1 {
		options.PageSize = 100
	}
	if options.PageSize > 500 {
		options.PageSize = 500
	}
	type queued struct {
		id    string
		depth int
	}
	queue := []queued{{id: options.RootID}}
	seen := map[string]bool{options.RootID: true}
	resultNodes := make([]NodeView, 0)
	resultEdges := make([]Edge, 0)
	cycleNodes := make([]string, 0)
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if current.depth >= options.Depth {
			continue
		}
		adjacent := g.out[current.id]
		if options.Direction == DirectionUpstream {
			adjacent = g.in[current.id]
		}
		for _, edge := range adjacent {
			nextID := edge.ToID
			if options.Direction == DirectionUpstream {
				nextID = edge.FromID
			}
			resultEdges = append(resultEdges, edge)
			if seen[nextID] {
				cycleNodes = append(cycleNodes, nextID)
				continue
			}
			seen[nextID] = true
			node := g.nodes[nextID]
			node.Depth = current.depth + 1
			resultNodes = append(resultNodes, node)
			queue = append(queue, queued{id: nextID, depth: node.Depth})
		}
	}
	sort.Slice(resultNodes, func(i, j int) bool {
		if resultNodes[i].Depth == resultNodes[j].Depth {
			return resultNodes[i].Name < resultNodes[j].Name
		}
		return resultNodes[i].Depth < resultNodes[j].Depth
	})
	start := (options.Page - 1) * options.PageSize
	if start > len(resultNodes) {
		start = len(resultNodes)
	}
	end := start + options.PageSize
	if end > len(resultNodes) {
		end = len(resultNodes)
	}
	return TraversalResult{RootID: options.RootID, Direction: options.Direction, Depth: options.Depth, Nodes: resultNodes[start:end], Edges: resultEdges, HasMore: end < len(resultNodes), Total: len(resultNodes), CycleNodes: uniqueIDs(cycleNodes)}, nil
}

// Cycles uses Tarjan's algorithm so each strongly connected component is reported once.
func (g *Graph) Cycles() []Cycle {
	index := 0
	indices := make(map[string]int)
	lowLink := make(map[string]int)
	onStack := make(map[string]bool)
	stack := make([]string, 0)
	cycles := make([]Cycle, 0)
	var visit func(string)
	visit = func(id string) {
		indices[id] = index
		lowLink[id] = index
		index++
		stack = append(stack, id)
		onStack[id] = true
		for _, edge := range g.out[id] {
			next := edge.ToID
			if _, visited := indices[next]; !visited {
				visit(next)
				if lowLink[next] < lowLink[id] {
					lowLink[id] = lowLink[next]
				}
			} else if onStack[next] && indices[next] < lowLink[id] {
				lowLink[id] = indices[next]
			}
		}
		if lowLink[id] != indices[id] {
			return
		}
		component := make([]string, 0)
		for len(stack) > 0 {
			last := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			onStack[last] = false
			component = append(component, last)
			if last == id {
				break
			}
		}
		if len(component) > 1 {
			sort.Strings(component)
			cycles = append(cycles, Cycle{Nodes: component, Size: len(component)})
		}
	}
	for id := range g.nodes {
		if _, visited := indices[id]; !visited {
			visit(id)
		}
	}
	sort.Slice(cycles, func(i, j int) bool { return cycles[i].Nodes[0] < cycles[j].Nodes[0] })
	return cycles
}

func (g *Graph) Topology() Topology {
	degree := make(map[string]int, len(g.nodes))
	ready := make([]string, 0)
	for id := range g.nodes {
		degree[id] = len(g.in[id])
		if degree[id] == 0 {
			ready = append(ready, id)
		}
	}
	layers := make([][]NodeView, 0)
	processed := 0
	for len(ready) > 0 {
		sort.Strings(ready)
		current := append([]string(nil), ready...)
		ready = ready[:0]
		layer := make([]NodeView, 0, len(current))
		for _, id := range current {
			layer = append(layer, g.nodes[id])
			processed++
			for _, edge := range g.out[id] {
				degree[edge.ToID]--
				if degree[edge.ToID] == 0 {
					ready = append(ready, edge.ToID)
				}
			}
		}
		layers = append(layers, layer)
	}
	cyclic := make([]string, 0)
	for id, value := range degree {
		if value > 0 {
			cyclic = append(cyclic, id)
		}
	}
	sort.Strings(cyclic)
	return Topology{Layers: layers, Cyclic: cyclic, Processed: processed}
}

func (g *Graph) Components() []Component {
	seen := make(map[string]bool, len(g.nodes))
	components := make([]Component, 0)
	for start := range g.nodes {
		if seen[start] {
			continue
		}
		queue := []string{start}
		seen[start] = true
		nodes := make([]NodeView, 0)
		edgeIDs := make(map[string]bool)
		for len(queue) > 0 {
			id := queue[0]
			queue = queue[1:]
			nodes = append(nodes, g.nodes[id])
			adjacent := append(append([]Edge(nil), g.out[id]...), g.in[id]...)
			for _, edge := range adjacent {
				edgeIDs[edge.ID] = true
				next := edge.ToID
				if next == id {
					next = edge.FromID
				}
				if !seen[next] {
					seen[next] = true
					queue = append(queue, next)
				}
			}
		}
		sort.Slice(nodes, func(i, j int) bool { return nodes[i].Name < nodes[j].Name })
		components = append(components, Component{ID: len(components) + 1, Nodes: nodes, Edges: len(edgeIDs)})
	}
	sort.Slice(components, func(i, j int) bool {
		if len(components[i].Nodes) == len(components[j].Nodes) {
			return components[i].Nodes[0].Name < components[j].Nodes[0].Name
		}
		return len(components[i].Nodes) > len(components[j].Nodes)
	})
	for i := range components {
		components[i].ID = i + 1
	}
	return components
}

func (g *Graph) Summary() GraphSummary {
	summary := GraphSummary{NodeCount: len(g.nodes), EdgeCount: len(g.edges), EdgesBySource: make(map[string]int), EdgesByVersion: make(map[string]int)}
	for _, node := range g.nodes {
		switch node.Type {
		case NodeDataset:
			summary.DatasetCount++
		case NodeField:
			summary.FieldCount++
		case NodeJob:
			summary.JobCount++
		}
	}
	for _, edge := range g.edges {
		summary.EdgesBySource[edge.Source]++
		summary.EdgesByVersion[edge.Version]++
	}
	summary.OrphanCount = len(g.Orphans())
	summary.CycleCount = len(g.Cycles())
	summary.ComponentCount = len(g.Components())
	return summary
}

func uniqueIDs(values []string) []string {
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	sort.Strings(out)
	return out
}
