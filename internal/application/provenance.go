package application

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/example/data-lineage-service/internal/domain"
)

// LineagePaths enumerates simple lineage paths from one root, capped by depth
// and result limit. Confidence is the product of edge confidence values.
func (s *Service) LineagePaths(ctx context.Context, query domain.PathQuery) ([]domain.LineagePath, error) {
	query = domain.NormalizePathQuery(query)
	g, err := s.BuildGraph(ctx)
	if err != nil {
		return nil, err
	}
	if _, ok := g.Node(query.RootID); !ok {
		return nil, fmt.Errorf("%w: root node %s", domain.ErrNotFound, query.RootID)
	}
	if !query.Direction.Valid() {
		return nil, fmt.Errorf("%w: invalid direction", domain.ErrInvalidInput)
	}
	edges, err := s.repo.ListEdges(ctx)
	if err != nil {
		return nil, fmt.Errorf("list edges: %w", err)
	}
	root, _ := g.Node(query.RootID)
	start := domain.PathNode{ID: root.ID, Type: root.Type, Name: root.Name}
	return enumeratePaths(g, edges, start, query.Direction, query.Depth, query.Limit), nil
}

// MaterializeAllPaths builds lineage paths from every dataset in parallel so a
// large graph can be analyzed without a single long-running traversal.
func (s *Service) MaterializeAllPaths(ctx context.Context, direction domain.Direction, depth, limit int) ([]domain.LineagePath, error) {
	if !direction.Valid() {
		return nil, fmt.Errorf("%w: invalid direction", domain.ErrInvalidInput)
	}
	if depth < 1 || depth > 25 {
		depth = 5
	}
	if limit < 1 || limit > 1000 {
		limit = 100
	}
	g, err := s.BuildGraph(ctx)
	if err != nil {
		return nil, err
	}
	edges, err := s.repo.ListEdges(ctx)
	if err != nil {
		return nil, fmt.Errorf("list edges: %w", err)
	}
	roots := make([]domain.PathNode, 0)
	for _, node := range g.Nodes() {
		if node.Type == domain.NodeDataset {
			roots = append(roots, domain.PathNode{ID: node.ID, Type: node.Type, Name: node.Name})
		}
	}
	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		all = make([]domain.LineagePath, 0, len(roots)*2)
	)
	for _, root := range roots {
		root := root
		wg.Add(1)
		go func() {
			defer wg.Done()
			paths := enumeratePaths(g, edges, root, direction, depth, limit)
			mu.Lock()
			all = append(all, paths...)
			mu.Unlock()
		}()
	}
	wg.Wait()
	sort.Slice(all, func(i, j int) bool {
		if all[i].RootID == all[j].RootID {
			return all[i].Hops < all[j].Hops
		}
		return all[i].RootID < all[j].RootID
	})
	return all, nil
}

func enumeratePaths(g *domain.Graph, edges []domain.Edge, root domain.PathNode, direction domain.Direction, depth, limit int) []domain.LineagePath {
	adj := make(map[string][]domain.Edge, len(edges))
	for _, edge := range edges {
		if direction == domain.DirectionDownstream {
			adj[edge.FromID] = append(adj[edge.FromID], edge)
		} else {
			adj[edge.ToID] = append(adj[edge.ToID], edge)
		}
	}
	paths := make([]domain.LineagePath, 0)
	var dfs func(current domain.PathNode, chain []domain.PathNode, seen map[string]bool, confidence float64)
	dfs = func(current domain.PathNode, chain []domain.PathNode, seen map[string]bool, confidence float64) {
		if len(paths) >= limit {
			return
		}
		// Snapshot the current chain so every emitted path owns an independent
		// backing array. Without this, paths appended during recursion would
		// share the same backing array and mutate each other.
		nodes := make([]domain.PathNode, len(chain))
		copy(nodes, chain)
		paths = append(paths, domain.LineagePath{RootID: root.ID, Direction: direction, Nodes: nodes, Hops: len(nodes) - 1, Confidence: confidence})
		if len(nodes)-1 >= depth {
			return
		}
		for _, edge := range adj[current.ID] {
			nextID := edge.ToID
			if direction == domain.DirectionUpstream {
				nextID = edge.FromID
			}
			if seen[nextID] {
				continue
			}
			next, ok := g.Node(nextID)
			if !ok {
				continue
			}
			nextSeen := cloneSeen(seen)
			nextSeen[nextID] = true
			nextConfidence := confidence
			if edge.Confidence > 0 {
				nextConfidence *= edge.Confidence
			}
			dfs(domain.PathNode{ID: next.ID, Type: next.Type, Name: next.Name}, append(chain, domain.PathNode{ID: next.ID, Type: next.Type, Name: next.Name}), nextSeen, nextConfidence)
		}
	}
	chain := make([]domain.PathNode, 1, depth+1)
	chain[0] = root
	dfs(root, chain, map[string]bool{root.ID: true}, 1.0)
	return paths
}

func cloneSeen(seen map[string]bool) map[string]bool {
	out := make(map[string]bool, len(seen))
	for k, v := range seen {
		out[k] = v
	}
	return out
}
