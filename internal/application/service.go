package application

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/example/data-lineage-service/internal/domain"
)

type Service struct {
	repo  domain.Repository
	clock domain.Clock
	ids   domain.IDGenerator
	jobs  chan string
}

type graphReader interface {
	GraphObjects(context.Context) ([]domain.Namespace, []domain.Dataset, []domain.Field, []domain.Job, []domain.Edge, error)
}

func (s *Service) BuildGraph(ctx context.Context) (*domain.Graph, error) {
	reader, ok := s.repo.(graphReader)
	if !ok {
		return nil, fmt.Errorf("%w: graph snapshot is unavailable", domain.ErrBatchFailed)
	}
	namespaces, datasets, fields, jobs, edges, err := reader.GraphObjects(ctx)
	if err != nil {
		return nil, fmt.Errorf("load graph objects: %w", err)
	}
	graph, err := domain.NewGraph(namespaces, datasets, fields, jobs, edges)
	if err != nil {
		return nil, fmt.Errorf("build graph: %w", err)
	}
	return graph, nil
}

func (s *Service) GraphSummary(ctx context.Context) (domain.GraphSummary, error) {
	g, err := s.BuildGraph(ctx)
	if err != nil {
		return domain.GraphSummary{}, err
	}
	return g.Summary(), nil
}

func (s *Service) GraphCycles(ctx context.Context) ([]domain.Cycle, error) {
	g, err := s.BuildGraph(ctx)
	if err != nil {
		return nil, err
	}
	return g.Cycles(), nil
}

func (s *Service) GraphTopology(ctx context.Context) (domain.Topology, error) {
	g, err := s.BuildGraph(ctx)
	if err != nil {
		return domain.Topology{}, err
	}
	return g.Topology(), nil
}

func (s *Service) GraphComponents(ctx context.Context) ([]domain.Component, error) {
	g, err := s.BuildGraph(ctx)
	if err != nil {
		return nil, err
	}
	return g.Components(), nil
}

func NewService(repo domain.Repository, clock domain.Clock, ids domain.IDGenerator, queueSize int) *Service {
	if queueSize < 1 {
		queueSize = 16
	}
	return &Service{repo: repo, clock: clock, ids: ids, jobs: make(chan string, queueSize)}
}

func (s *Service) Queue() <-chan string { return s.jobs }

func (s *Service) CreateNamespace(ctx context.Context, name, description string) (domain.Namespace, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Namespace{}, fmt.Errorf("%w: namespace name is required", domain.ErrInvalidInput)
	}
	n := domain.Namespace{ID: s.ids.NewID("ns"), Name: name, Description: strings.TrimSpace(description), CreatedAt: s.clock.Now()}
	if err := s.repo.CreateNamespace(ctx, n); err != nil {
		return domain.Namespace{}, fmt.Errorf("create namespace: %w", err)
	}
	return n, nil
}

func (s *Service) CreateDataset(ctx context.Context, namespaceID, name, description string) (domain.Dataset, error) {
	if strings.TrimSpace(namespaceID) == "" || strings.TrimSpace(name) == "" {
		return domain.Dataset{}, fmt.Errorf("%w: namespace and name are required", domain.ErrInvalidInput)
	}
	if _, err := s.repo.GetNamespace(ctx, namespaceID); err != nil {
		return domain.Dataset{}, fmt.Errorf("validate namespace: %w", err)
	}
	now := s.clock.Now()
	d := domain.Dataset{ID: s.ids.NewID("ds"), NamespaceID: namespaceID, Name: strings.TrimSpace(name), Description: strings.TrimSpace(description), Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.CreateDataset(ctx, d); err != nil {
		return domain.Dataset{}, fmt.Errorf("create dataset: %w", err)
	}
	return d, nil
}

func (s *Service) CreateField(ctx context.Context, datasetID, name, dataType string, ordinal int) (domain.Field, error) {
	if strings.TrimSpace(datasetID) == "" || strings.TrimSpace(name) == "" {
		return domain.Field{}, fmt.Errorf("%w: dataset and field name are required", domain.ErrInvalidInput)
	}
	if _, err := s.repo.GetDataset(ctx, datasetID); err != nil {
		return domain.Field{}, fmt.Errorf("validate dataset: %w", err)
	}
	f := domain.Field{ID: s.ids.NewID("fld"), DatasetID: datasetID, Name: strings.TrimSpace(name), DataType: strings.TrimSpace(dataType), Ordinal: ordinal, CreatedAt: s.clock.Now()}
	if err := s.repo.CreateField(ctx, f); err != nil {
		return domain.Field{}, fmt.Errorf("create field: %w", err)
	}
	return f, nil
}

func (s *Service) CreateJob(ctx context.Context, name, owner, description string) (domain.Job, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Job{}, fmt.Errorf("%w: job name is required", domain.ErrInvalidInput)
	}
	j := domain.Job{ID: s.ids.NewID("job"), Name: strings.TrimSpace(name), Owner: strings.TrimSpace(owner), Description: strings.TrimSpace(description), CreatedAt: s.clock.Now()}
	if err := s.repo.CreateJob(ctx, j); err != nil {
		return domain.Job{}, fmt.Errorf("create job: %w", err)
	}
	return j, nil
}

func (s *Service) SubmitImport(ctx context.Context, key string, req domain.ImportRequest) (domain.Batch, bool, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return domain.Batch{}, false, fmt.Errorf("%w: Idempotency-Key is required", domain.ErrInvalidInput)
	}
	if len(req.Edges) == 0 || len(req.Edges) > 5000 {
		return domain.Batch{}, false, fmt.Errorf("%w: edges must contain 1..5000 items", domain.ErrInvalidInput)
	}
	if old, err := s.repo.FindBatchByIdempotency(ctx, key); err == nil {
		return old, true, nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return domain.Batch{}, false, fmt.Errorf("find idempotency key: %w", err)
	}
	for i := range req.Edges {
		if err := req.Edges[i].Validate(); err != nil {
			return domain.Batch{}, false, fmt.Errorf("validate edge %d: %w", i, err)
		}
	}
	batch := domain.Batch{ID: s.ids.NewID("batch"), IdempotencyKey: key, Status: domain.BatchPending, EdgeCount: len(req.Edges), CreatedAt: s.clock.Now()}
	if err := s.repo.CreateBatch(ctx, batch, req.Edges); err != nil {
		return domain.Batch{}, false, fmt.Errorf("create import batch: %w", err)
	}
	select {
	case s.jobs <- batch.ID:
	default:
		_ = s.repo.SetBatchStatus(ctx, batch.ID, domain.BatchFailed, "worker queue is full")
	}
	return batch, false, nil
}

func (s *Service) ProcessBatch(ctx context.Context, id string) (err error) {
	batch, err := s.repo.GetBatch(ctx, id)
	if err != nil {
		return fmt.Errorf("get batch: %w", err)
	}
	if batch.Status != domain.BatchPending {
		return nil
	}
	if err := s.repo.SetBatchStatus(ctx, id, domain.BatchRunning, ""); err != nil {
		return fmt.Errorf("start batch: %w", err)
	}
	// The memory adapter stores the original request edges under the batch ID.
	edges, err := s.repoEdges(ctx, id)
	if err != nil {
		_ = s.repo.SetBatchStatus(ctx, id, domain.BatchFailed, err.Error())
		_ = s.repo.DeleteBatchEdges(ctx, id)
		return err
	}
	accepted, rejected, err := s.repo.AcceptBatchEdges(ctx, id, edges)
	if err != nil {
		_ = s.repo.DeleteBatchEdges(ctx, id)
		_ = s.repo.SetBatchStatus(ctx, id, domain.BatchFailed, err.Error())
		return fmt.Errorf("index batch: %w", err)
	}
	message := fmt.Sprintf("indexed %d edges, rejected %d", accepted, rejected)
	if rejected > 0 {
		_ = s.repo.DeleteBatchEdges(ctx, id)
		_ = s.repo.SetBatchStatus(ctx, id, domain.BatchFailed, message)
		return fmt.Errorf("%w: %s", domain.ErrBatchFailed, message)
	}
	if err := s.repo.SetBatchStatus(ctx, id, domain.BatchDone, message); err != nil {
		return fmt.Errorf("finish batch: %w", err)
	}
	return nil
}

type edgeReader interface {
	BatchEdges(context.Context, string) ([]domain.Edge, error)
}

func (s *Service) repoEdges(ctx context.Context, id string) (edges []domain.Edge, err error) {
	r, ok := s.repo.(edgeReader)
	if !ok {
		return nil, fmt.Errorf("%w: adapter does not expose pending edges", domain.ErrBatchFailed)
	}
	return r.BatchEdges(ctx, id)
}

func (s *Service) GetBatch(ctx context.Context, id string) (domain.Batch, error) {
	b, err := s.repo.GetBatch(ctx, id)
	if err != nil {
		return b, fmt.Errorf("get batch: %w", err)
	}
	return b, nil
}
func (s *Service) GetNamespace(ctx context.Context, id string) (domain.Namespace, error) {
	n, e := s.repo.GetNamespace(ctx, id)
	if e != nil {
		return n, fmt.Errorf("get namespace: %w", e)
	}
	return n, nil
}
func (s *Service) GetDataset(ctx context.Context, id string) (domain.Dataset, error) {
	d, e := s.repo.GetDataset(ctx, id)
	if e != nil {
		return d, fmt.Errorf("get dataset: %w", e)
	}
	return d, nil
}
func (s *Service) GetField(ctx context.Context, id string) (domain.Field, error) {
	f, e := s.repo.GetField(ctx, id)
	if e != nil {
		return f, fmt.Errorf("get field: %w", e)
	}
	return f, nil
}
func (s *Service) GetJob(ctx context.Context, id string) (domain.Job, error) {
	j, e := s.repo.GetJob(ctx, id)
	if e != nil {
		return j, fmt.Errorf("get job: %w", e)
	}
	return j, nil
}
func (s *Service) ListNamespaces(ctx context.Context) ([]domain.Namespace, error) {
	v, e := s.repo.ListNamespaces(ctx)
	if e != nil {
		return nil, fmt.Errorf("list namespaces: %w", e)
	}
	return v, nil
}
func (s *Service) ListDatasets(ctx context.Context, ns string) ([]domain.Dataset, error) {
	v, e := s.repo.ListDatasets(ctx, ns)
	if e != nil {
		return nil, fmt.Errorf("list datasets: %w", e)
	}
	return v, nil
}
func (s *Service) ListFields(ctx context.Context, ds string) ([]domain.Field, error) {
	v, e := s.repo.ListFields(ctx, ds)
	if e != nil {
		return nil, fmt.Errorf("list fields: %w", e)
	}
	return v, nil
}
func (s *Service) ListJobs(ctx context.Context) ([]domain.Job, error) {
	v, e := s.repo.ListJobs(ctx)
	if e != nil {
		return nil, fmt.Errorf("list jobs: %w", e)
	}
	return v, nil
}
func (s *Service) ListEdges(ctx context.Context) ([]domain.Edge, error) {
	v, e := s.repo.ListEdges(ctx)
	if e != nil {
		return nil, fmt.Errorf("list edges: %w", e)
	}
	return v, nil
}

func (s *Service) Traverse(ctx context.Context, o domain.ImpactOptions) (domain.TraversalResult, error) {
	if graph, graphErr := s.BuildGraph(ctx); graphErr == nil {
		return graph.Traverse(o)
	}
	if strings.TrimSpace(o.RootID) == "" {
		return domain.TraversalResult{}, fmt.Errorf("%w: root is required", domain.ErrInvalidInput)
	}
	if !o.Direction.Valid() {
		return domain.TraversalResult{}, fmt.Errorf("%w: invalid direction", domain.ErrInvalidInput)
	}
	if o.Depth <= 0 {
		o.Depth = 5
	}
	if o.Depth > 25 {
		return domain.TraversalResult{}, fmt.Errorf("%w: maximum is 25", domain.ErrDepthExceeded)
	}
	if o.Page <= 0 {
		o.Page = 1
	}
	if o.PageSize <= 0 {
		o.PageSize = 100
	}
	if o.PageSize > 500 {
		o.PageSize = 500
	}
	edges, err := s.repo.ListEdges(ctx)
	if err != nil {
		return domain.TraversalResult{}, fmt.Errorf("list graph: %w", err)
	}
	adj := make(map[string][]domain.Edge)
	for _, e := range edges {
		if o.Direction == domain.DirectionDownstream {
			adj[e.FromID] = append(adj[e.FromID], e)
		} else {
			adj[e.ToID] = append(adj[e.ToID], e)
		}
	}
	q := []struct {
		id    string
		depth int
	}{{o.RootID, 0}}
	seen := map[string]bool{o.RootID: true}
	nodes := make([]domain.NodeView, 0)
	selected := make([]domain.Edge, 0)
	cycles := make([]string, 0)
	for len(q) > 0 {
		cur := q[0]
		q = q[1:]
		if cur.depth >= o.Depth {
			continue
		}
		for _, e := range adj[cur.id] {
			next := e.ToID
			if o.Direction == domain.DirectionUpstream {
				next = e.FromID
			}
			selected = append(selected, e)
			if seen[next] {
				cycles = append(cycles, next)
				continue
			}
			seen[next] = true
			q = append(q, struct {
				id    string
				depth int
			}{next, cur.depth + 1})
			nodes = append(nodes, domain.NodeView{ID: next, Type: nodeType(e, next), Depth: cur.depth + 1})
		}
	}
	for i := range nodes {
		for _, e := range edges {
			if e.FromID == nodes[i].ID {
				nodes[i].Children++
			}
			if e.ToID == nodes[i].ID {
				nodes[i].Parents++
			}
		}
	}
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].Depth == nodes[j].Depth {
			return nodes[i].ID < nodes[j].ID
		}
		return nodes[i].Depth < nodes[j].Depth
	})
	start := (o.Page - 1) * o.PageSize
	if start > len(nodes) {
		start = len(nodes)
	}
	end := start + o.PageSize
	if end > len(nodes) {
		end = len(nodes)
	}
	return domain.TraversalResult{RootID: o.RootID, Direction: o.Direction, Depth: o.Depth, Nodes: nodes[start:end], Edges: selected, HasMore: end < len(nodes), Total: len(nodes), CycleNodes: unique(cycles)}, nil
}

func nodeType(e domain.Edge, id string) domain.NodeType {
	if e.FromID == id {
		return e.FromType
	}
	return e.ToType
}
func unique(v []string) []string {
	m := map[string]bool{}
	o := []string{}
	for _, x := range v {
		if !m[x] {
			m[x] = true
			o = append(o, x)
		}
	}
	return o
}

func (s *Service) DetectOrphans(ctx context.Context) ([]domain.NodeView, error) {
	edges, e := s.repo.ListEdges(ctx)
	if e != nil {
		return nil, fmt.Errorf("list graph: %w", e)
	}
	all := map[string]domain.NodeView{}
	for _, x := range edges {
		all[x.FromID] = domain.NodeView{ID: x.FromID, Type: x.FromType}
		all[x.ToID] = domain.NodeView{ID: x.ToID, Type: x.ToType}
	}
	connected := map[string]bool{}
	for _, x := range edges {
		connected[x.FromID] = true
		connected[x.ToID] = true
	}
	out := []domain.NodeView{}
	for id, n := range all {
		if !connected[id] {
			out = append(out, n)
		}
	}
	return out, nil
}

func (s *Service) CreateSnapshot(ctx context.Context, name string) (domain.Snapshot, error) {
	if strings.TrimSpace(name) == "" {
		return domain.Snapshot{}, fmt.Errorf("%w: snapshot name required", domain.ErrInvalidInput)
	}
	edges, e := s.repo.ListEdges(ctx)
	if e != nil {
		return domain.Snapshot{}, fmt.Errorf("snapshot graph: %w", e)
	}
	snaps, _ := s.repo.ListSnapshots(ctx)
	x := domain.Snapshot{ID: s.ids.NewID("snap"), Name: name, Version: len(snaps) + 1, EdgeCount: len(edges), CreatedAt: s.clock.Now()}
	if e = s.repo.CreateSnapshot(ctx, x); e != nil {
		return x, fmt.Errorf("create snapshot: %w", e)
	}
	return x, nil
}
func (s *Service) ListSnapshots(ctx context.Context) ([]domain.Snapshot, error) {
	v, e := s.repo.ListSnapshots(ctx)
	if e != nil {
		return nil, fmt.Errorf("list snapshots: %w", e)
	}
	return v, nil
}

var _ = time.Second
