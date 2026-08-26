package domain

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// NodeType identifies the three graph node kinds supported by the service.
type NodeType string

const (
	NodeDataset NodeType = "dataset"
	NodeField   NodeType = "field"
	NodeJob     NodeType = "job"
)

type BatchStatus string

const (
	BatchPending BatchStatus = "pending"
	BatchRunning BatchStatus = "running"
	BatchDone    BatchStatus = "completed"
	BatchFailed  BatchStatus = "failed"
)

type Direction string

const (
	DirectionUpstream   Direction = "upstream"
	DirectionDownstream Direction = "downstream"
)

type Namespace struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type Dataset struct {
	ID          string    `json:"id"`
	NamespaceID string    `json:"namespace_id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Version     int       `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Field struct {
	ID        string    `json:"id"`
	DatasetID string    `json:"dataset_id"`
	Name      string    `json:"name"`
	DataType  string    `json:"data_type"`
	Ordinal   int       `json:"ordinal"`
	CreatedAt time.Time `json:"created_at"`
}

type Job struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Owner       string    `json:"owner,omitempty"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type Edge struct {
	ID         string    `json:"id"`
	FromID     string    `json:"from_id"`
	FromType   NodeType  `json:"from_type"`
	ToID       string    `json:"to_id"`
	ToType     NodeType  `json:"to_type"`
	Source     string    `json:"source"`
	Version    string    `json:"version,omitempty"`
	Confidence float64   `json:"confidence,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type Snapshot struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Version   int       `json:"version"`
	EdgeCount int       `json:"edge_count"`
	CreatedAt time.Time `json:"created_at"`
}

type Batch struct {
	ID             string      `json:"id"`
	IdempotencyKey string      `json:"idempotency_key"`
	Status         BatchStatus `json:"status"`
	EdgeCount      int         `json:"edge_count"`
	Accepted       int         `json:"accepted"`
	Rejected       int         `json:"rejected"`
	ErrorMessage   string      `json:"error_message,omitempty"`
	CreatedAt      time.Time   `json:"created_at"`
	StartedAt      *time.Time  `json:"started_at,omitempty"`
	FinishedAt     *time.Time  `json:"finished_at,omitempty"`
}

type ImportEdge struct {
	FromID     string   `json:"from_id"`
	FromType   NodeType `json:"from_type"`
	ToID       string   `json:"to_id"`
	ToType     NodeType `json:"to_type"`
	Source     string   `json:"source"`
	Version    string   `json:"version,omitempty"`
	Confidence float64  `json:"confidence,omitempty"`
}

type ImportRequest struct {
	Edges  []ImportEdge `json:"edges"`
	Source string       `json:"source,omitempty"`
}

func (e Edge) Validate() error {
	if e.ID == "" || e.FromID == "" || e.ToID == "" {
		return fmt.Errorf("%w: edge identifiers are required", ErrInvalidInput)
	}
	if !e.FromType.Valid() || !e.ToType.Valid() {
		return fmt.Errorf("%w: edge node type is invalid", ErrInvalidInput)
	}
	if e.FromID == e.ToID {
		return fmt.Errorf("%w: self edge %s", ErrConflict, e.ID)
	}
	if e.Confidence < 0 || e.Confidence > 1 {
		return fmt.Errorf("%w: edge confidence must be between 0 and 1", ErrInvalidInput)
	}
	return nil
}

type TraversalResult struct {
	RootID      string     `json:"root_id"`
	Direction   Direction  `json:"direction"`
	Depth       int        `json:"depth"`
	Nodes       []NodeView `json:"nodes"`
	Edges       []Edge     `json:"edges"`
	HasMore     bool       `json:"has_more"`
	Total       int        `json:"total"`
	CycleNodes  []string   `json:"cycle_nodes,omitempty"`
	OrphanNodes []string   `json:"orphan_nodes,omitempty"`
}

type NodeView struct {
	ID       string   `json:"id"`
	Type     NodeType `json:"type"`
	Name     string   `json:"name"`
	Depth    int      `json:"depth"`
	Parents  int      `json:"parents"`
	Children int      `json:"children"`
}

type ImpactOptions struct {
	RootID    string
	Direction Direction
	Depth     int
	Page      int
	PageSize  int
}

func (n NodeType) Valid() bool {
	return n == NodeDataset || n == NodeField || n == NodeJob
}

func (d Direction) Valid() bool {
	return d == DirectionUpstream || d == DirectionDownstream
}

func (r ImportEdge) Validate() error {
	if strings.TrimSpace(r.FromID) == "" || strings.TrimSpace(r.ToID) == "" {
		return fmt.Errorf("%w: edge endpoints are required", ErrInvalidInput)
	}
	if !r.FromType.Valid() || !r.ToType.Valid() {
		return fmt.Errorf("%w: unsupported node type", ErrInvalidInput)
	}
	if r.FromID == r.ToID {
		return fmt.Errorf("%w: self edge %s", ErrConflict, r.FromID)
	}
	if r.Confidence < 0 || r.Confidence > 1 {
		return fmt.Errorf("%w: confidence must be between 0 and 1", ErrInvalidInput)
	}
	return nil
}

// Repository is the persistence boundary. Implementations may use memory or a database.
type Repository interface {
	CreateNamespace(context.Context, Namespace) error
	GetNamespace(context.Context, string) (Namespace, error)
	ListNamespaces(context.Context) ([]Namespace, error)
	CreateDataset(context.Context, Dataset) error
	GetDataset(context.Context, string) (Dataset, error)
	ListDatasets(context.Context, string) ([]Dataset, error)
	CreateField(context.Context, Field) error
	GetField(context.Context, string) (Field, error)
	ListFields(context.Context, string) ([]Field, error)
	CreateJob(context.Context, Job) error
	GetJob(context.Context, string) (Job, error)
	ListJobs(context.Context) ([]Job, error)
	CreateBatch(context.Context, Batch, []ImportEdge) error
	GetBatch(context.Context, string) (Batch, error)
	SetBatchStatus(context.Context, string, BatchStatus, string) error
	AcceptBatchEdges(context.Context, string, []Edge) (int, int, error)
	DeleteBatchEdges(context.Context, string) error
	ListEdges(context.Context) ([]Edge, error)
	GetSnapshot(context.Context, string) (Snapshot, error)
	CreateSnapshot(context.Context, Snapshot) error
	ListSnapshots(context.Context) ([]Snapshot, error)
	DeleteSnapshot(context.Context, string) error
	FindBatchByIdempotency(context.Context, string) (Batch, error)
}

// Clock makes time deterministic for alternate adapters and tests.
type Clock interface{ Now() time.Time }

// IDGenerator creates stable IDs without coupling the domain to UUID libraries.
type IDGenerator interface{ NewID(prefix string) string }
