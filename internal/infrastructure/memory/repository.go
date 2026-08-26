package memory

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/example/data-lineage-service/internal/domain"
)

// Repository is a concurrency-safe in-memory adapter used for local development.
// Its indexes mirror the constraints that a SQL adapter would enforce.
type Repository struct {
	mu         sync.RWMutex
	namespaces map[string]domain.Namespace
	datasets   map[string]domain.Dataset
	fields     map[string]domain.Field
	jobs       map[string]domain.Job
	batches    map[string]domain.Batch
	batchEdges map[string][]domain.Edge
	edges      map[string]domain.Edge
	snapshots  map[string]domain.Snapshot
	keys       map[string]string
}

func NewRepository() *Repository {
	return &Repository{namespaces: map[string]domain.Namespace{}, datasets: map[string]domain.Dataset{}, fields: map[string]domain.Field{}, jobs: map[string]domain.Job{}, batches: map[string]domain.Batch{}, batchEdges: map[string][]domain.Edge{}, edges: map[string]domain.Edge{}, snapshots: map[string]domain.Snapshot{}, keys: map[string]string{}}
}
func check(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

func (r *Repository) CreateNamespace(ctx context.Context, n domain.Namespace) error {
	if e := check(ctx); e != nil {
		return e
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, x := range r.namespaces {
		if x.Name == n.Name {
			return fmt.Errorf("%w: namespace name", domain.ErrAlreadyExists)
		}
	}
	r.namespaces[n.ID] = n
	return nil
}
func (r *Repository) GetNamespace(ctx context.Context, id string) (domain.Namespace, error) {
	if e := check(ctx); e != nil {
		return domain.Namespace{}, e
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	n, ok := r.namespaces[id]
	if !ok {
		return domain.Namespace{}, domain.ErrNotFound
	}
	return n, nil
}
func (r *Repository) ListNamespaces(ctx context.Context) ([]domain.Namespace, error) {
	if e := check(ctx); e != nil {
		return nil, e
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Namespace, 0, len(r.namespaces))
	for _, x := range r.namespaces {
		out = append(out, x)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (r *Repository) CreateDataset(ctx context.Context, d domain.Dataset) error {
	if e := check(ctx); e != nil {
		return e
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.namespaces[d.NamespaceID]; !ok {
		return domain.ErrNotFound
	}
	for _, x := range r.datasets {
		if x.NamespaceID == d.NamespaceID && x.Name == d.Name {
			return fmt.Errorf("%w: dataset name", domain.ErrAlreadyExists)
		}
	}
	r.datasets[d.ID] = d
	return nil
}
func (r *Repository) GetDataset(ctx context.Context, id string) (domain.Dataset, error) {
	if e := check(ctx); e != nil {
		return domain.Dataset{}, e
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, ok := r.datasets[id]
	if !ok {
		return domain.Dataset{}, domain.ErrNotFound
	}
	return d, nil
}
func (r *Repository) ListDatasets(ctx context.Context, ns string) ([]domain.Dataset, error) {
	if e := check(ctx); e != nil {
		return nil, e
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []domain.Dataset{}
	for _, d := range r.datasets {
		if ns == "" || d.NamespaceID == ns {
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (r *Repository) CreateField(ctx context.Context, f domain.Field) error {
	if e := check(ctx); e != nil {
		return e
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.datasets[f.DatasetID]; !ok {
		return domain.ErrNotFound
	}
	for _, x := range r.fields {
		if x.DatasetID == f.DatasetID && x.Name == f.Name {
			return fmt.Errorf("%w: field name", domain.ErrAlreadyExists)
		}
	}
	r.fields[f.ID] = f
	return nil
}
func (r *Repository) GetField(ctx context.Context, id string) (domain.Field, error) {
	if e := check(ctx); e != nil {
		return domain.Field{}, e
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	f, ok := r.fields[id]
	if !ok {
		return domain.Field{}, domain.ErrNotFound
	}
	return f, nil
}
func (r *Repository) ListFields(ctx context.Context, ds string) ([]domain.Field, error) {
	if e := check(ctx); e != nil {
		return nil, e
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []domain.Field{}
	for _, f := range r.fields {
		if ds == "" || f.DatasetID == ds {
			out = append(out, f)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Ordinal == out[j].Ordinal {
			return out[i].Name < out[j].Name
		}
		return out[i].Ordinal < out[j].Ordinal
	})
	return out, nil
}

func (r *Repository) CreateJob(ctx context.Context, j domain.Job) error {
	if e := check(ctx); e != nil {
		return e
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, x := range r.jobs {
		if x.Name == j.Name {
			return fmt.Errorf("%w: job name", domain.ErrAlreadyExists)
		}
	}
	r.jobs[j.ID] = j
	return nil
}
func (r *Repository) GetJob(ctx context.Context, id string) (domain.Job, error) {
	if e := check(ctx); e != nil {
		return domain.Job{}, e
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	j, ok := r.jobs[id]
	if !ok {
		return domain.Job{}, domain.ErrNotFound
	}
	return j, nil
}
func (r *Repository) ListJobs(ctx context.Context) ([]domain.Job, error) {
	if e := check(ctx); e != nil {
		return nil, e
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []domain.Job{}
	for _, j := range r.jobs {
		out = append(out, j)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (r *Repository) CreateBatch(ctx context.Context, b domain.Batch, raw []domain.ImportEdge) error {
	if e := check(ctx); e != nil {
		return e
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.keys[b.IdempotencyKey]; ok {
		return domain.ErrIdempotency
	}
	r.batches[b.ID] = b
	r.keys[b.IdempotencyKey] = b.ID
	converted := make([]domain.Edge, 0, len(raw))
	for i, x := range raw {
		converted = append(converted, domain.Edge{ID: fmt.Sprintf("%s-edge-%06d", b.ID, i+1), FromID: x.FromID, FromType: x.FromType, ToID: x.ToID, ToType: x.ToType, Source: x.Source, Version: x.Version, Confidence: x.Confidence, CreatedAt: b.CreatedAt})
	}
	r.batchEdges[b.ID] = converted
	return nil
}
func (r *Repository) GetBatch(ctx context.Context, id string) (domain.Batch, error) {
	if e := check(ctx); e != nil {
		return domain.Batch{}, e
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.batches[id]
	if !ok {
		return domain.Batch{}, domain.ErrNotFound
	}
	return b, nil
}
func (r *Repository) FindBatchByIdempotency(ctx context.Context, key string) (domain.Batch, error) {
	if e := check(ctx); e != nil {
		return domain.Batch{}, e
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, ok := r.keys[key]
	if !ok {
		return domain.Batch{}, domain.ErrNotFound
	}
	return r.batches[id], nil
}
func (r *Repository) SetBatchStatus(ctx context.Context, id string, status domain.BatchStatus, msg string) error {
	if e := check(ctx); e != nil {
		return e
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.batches[id]
	if !ok {
		return domain.ErrNotFound
	}
	b.Status = status
	b.ErrorMessage = ""
	if status == domain.BatchFailed {
		b.ErrorMessage = msg
	}
	now := b.CreatedAt
	if status == domain.BatchRunning {
		b.StartedAt = &now
	}
	if status == domain.BatchDone || status == domain.BatchFailed {
		b.FinishedAt = &now
	}
	r.batches[id] = b
	return nil
}
func (r *Repository) BatchEdges(ctx context.Context, id string) ([]domain.Edge, error) {
	if e := check(ctx); e != nil {
		return nil, e
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.batchEdges[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return append([]domain.Edge(nil), v...), nil
}
func (r *Repository) AcceptBatchEdges(ctx context.Context, id string, edges []domain.Edge) (int, int, error) {
	if e := check(ctx); e != nil {
		return 0, 0, e
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.batches[id]; !ok {
		return 0, 0, domain.ErrNotFound
	}
	accepted, rejected := 0, 0
	for _, e := range edges {
		if _, ok := r.edges[e.ID]; ok {
			accepted++
			continue
		}
		if e.FromID == e.ToID {
			rejected++
			continue
		}
		if !r.nodeExists(e.FromID, e.FromType) || !r.nodeExists(e.ToID, e.ToType) {
			rejected++
			continue
		}
		duplicate := false
		for _, old := range r.edges {
			if old.FromID == e.FromID && old.ToID == e.ToID && old.Version == e.Version {
				duplicate = true
				break
			}
		}
		if duplicate {
			accepted++
			continue
		}
		r.edges[e.ID] = e
		accepted++
	}
	return accepted, rejected, nil
}
func (r *Repository) DeleteBatchEdges(ctx context.Context, id string) error {
	if e := check(ctx); e != nil {
		return e
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	pending, ok := r.batchEdges[id]
	if !ok {
		return domain.ErrNotFound
	}
	for _, e := range pending {
		delete(r.edges, e.ID)
	}
	delete(r.batchEdges, id)
	return nil
}
func (r *Repository) nodeExists(id string, t domain.NodeType) bool {
	switch t {
	case domain.NodeDataset:
		_, ok := r.datasets[id]
		return ok
	case domain.NodeField:
		_, ok := r.fields[id]
		return ok
	case domain.NodeJob:
		_, ok := r.jobs[id]
		return ok
	}
	return false
}
func (r *Repository) ListEdges(ctx context.Context) ([]domain.Edge, error) {
	if e := check(ctx); e != nil {
		return nil, e
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Edge, 0, len(r.edges))
	for _, e := range r.edges {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}
func (r *Repository) GetSnapshot(ctx context.Context, id string) (domain.Snapshot, error) {
	if e := check(ctx); e != nil {
		return domain.Snapshot{}, e
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.snapshots[id]
	if !ok {
		return domain.Snapshot{}, domain.ErrNotFound
	}
	return s, nil
}
func (r *Repository) CreateSnapshot(ctx context.Context, s domain.Snapshot) error {
	if e := check(ctx); e != nil {
		return e
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.snapshots[s.ID] = s
	return nil
}
func (r *Repository) ListSnapshots(ctx context.Context) ([]domain.Snapshot, error) {
	if e := check(ctx); e != nil {
		return nil, e
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []domain.Snapshot{}
	for _, s := range r.snapshots {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}

func (r *Repository) DeleteSnapshot(ctx context.Context, id string) error {
	if e := check(ctx); e != nil {
		return e
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.snapshots[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.snapshots, id)
	return nil
}

func (r *Repository) GraphStats(ctx context.Context) (map[string]int, error) {
	e := check(ctx)
	if e != nil {
		return nil, e
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	in, out := map[string]int{}, map[string]int{}
	for _, x := range r.edges {
		out[x.FromID]++
		in[x.ToID]++
	}
	return map[string]int{"nodes": len(r.datasets) + len(r.fields) + len(r.jobs), "edges": len(r.edges), "sources": len(out), "sinks": len(in)}, nil
}

// GraphObjects exposes the complete graph snapshot to domain-level analyzers.
func (r *Repository) GraphObjects(ctx context.Context) ([]domain.Namespace, []domain.Dataset, []domain.Field, []domain.Job, []domain.Edge, error) {
	if e := check(ctx); e != nil {
		return nil, nil, nil, nil, nil, e
	}
	n, e := r.ListNamespaces(ctx)
	if e != nil {
		return nil, nil, nil, nil, nil, e
	}
	d, e := r.ListDatasets(ctx, "")
	if e != nil {
		return nil, nil, nil, nil, nil, e
	}
	f, e := r.ListFields(ctx, "")
	if e != nil {
		return nil, nil, nil, nil, nil, e
	}
	j, e := r.ListJobs(ctx)
	if e != nil {
		return nil, nil, nil, nil, nil, e
	}
	x, e := r.ListEdges(ctx)
	if e != nil {
		return nil, nil, nil, nil, nil, e
	}
	return n, d, f, j, x, nil
}
