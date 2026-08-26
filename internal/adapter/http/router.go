package httpadapter

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/example/data-lineage-service/internal/application"
	"github.com/example/data-lineage-service/internal/domain"
	"github.com/example/data-lineage-service/internal/infrastructure/metrics"
)

type Handler struct {
	service *application.Service
	metrics *metrics.Registry
	log     *slog.Logger
}

var routeSet = make(map[string]bool)
var pathSet = make(map[string]bool)

func RegisterRoute(method, path string) { routeSet[method+" "+path] = true }

func NewHandler(s *application.Service, m *metrics.Registry, l *slog.Logger) *Handler {
	return &Handler{service: s, metrics: m, log: l}
}

func RegisterPath(path string) { pathSet[path] = true }
func (h *Handler) Router(id func() string, timeout time.Duration) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.health)
	mux.HandleFunc("GET /readyz", h.health)
	mux.Handle("GET /metrics", h.metrics)
	mux.HandleFunc("POST /v1/namespaces", h.createNamespace)
	mux.HandleFunc("GET /v1/namespaces", h.listNamespaces)
	mux.HandleFunc("POST /v1/datasets", h.createDataset)
	mux.HandleFunc("GET /v1/datasets", h.listDatasets)
	mux.HandleFunc("GET /v1/datasets/{id}", h.getDataset)
	mux.HandleFunc("POST /v1/fields", h.createField)
	mux.HandleFunc("GET /v1/fields", h.listFields)
	mux.HandleFunc("GET /v1/fields/{id}", h.getField)
	mux.HandleFunc("POST /v1/jobs", h.createJob)
	mux.HandleFunc("GET /v1/jobs", h.listJobs)
	mux.HandleFunc("POST /v1/lineage/batches", h.submitBatch)
	mux.HandleFunc("GET /v1/lineage/batches/{id}", h.getBatch)
	mux.HandleFunc("GET /v1/lineage/impact", h.impact)
	mux.HandleFunc("GET /v1/lineage/orphans", h.orphans)
	mux.HandleFunc("GET /v1/lineage/cycles", h.cycles)
	mux.HandleFunc("GET /v1/lineage/topology", h.topology)
	mux.HandleFunc("GET /v1/lineage/components", h.components)
	mux.HandleFunc("GET /v1/lineage/summary", h.summary)
	mux.HandleFunc("GET /v1/lineage/edges", h.edges)
	mux.HandleFunc("GET /v1/lineage/edges/filter", h.filterEdges)
	mux.HandleFunc("POST /v1/lineage/snapshots", h.snapshot)
	mux.HandleFunc("GET /v1/lineage/snapshots", h.snapshots)
	mux.HandleFunc("GET /v1/lineage/paths", h.lineagePaths)
	mux.HandleFunc("GET /v1/lineage/materialize", h.materializePaths)
	mux.HandleFunc("POST /v1/lineage/retention", h.applyRetention)
	mux.HandleFunc("GET /v1/lineage/quality", h.lineageQuality)
	return Middleware(mux, h.log, h.metrics, id, timeout)
}
func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "data-lineage"})
}
func (h *Handler) createNamespace(w http.ResponseWriter, r *http.Request) {
	var x struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if e := decode(r, &x); e != nil {
		writeError(w, e)
		return
	}
	n, e := h.service.CreateNamespace(r.Context(), x.Name, x.Description)
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusCreated, n)
}
func (h *Handler) listNamespaces(w http.ResponseWriter, r *http.Request) {
	v, e := h.service.ListNamespaces(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": v, "count": len(v)})
}
func (h *Handler) createDataset(w http.ResponseWriter, r *http.Request) {
	var x struct {
		NamespaceID string `json:"namespace_id"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if e := decode(r, &x); e != nil {
		writeError(w, e)
		return
	}
	d, e := h.service.CreateDataset(r.Context(), x.NamespaceID, x.Name, x.Description)
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusCreated, d)
}
func (h *Handler) listDatasets(w http.ResponseWriter, r *http.Request) {
	v, e := h.service.ListDatasets(r.Context(), r.URL.Query().Get("namespace_id"))
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": v, "count": len(v)})
}
func (h *Handler) getDataset(w http.ResponseWriter, r *http.Request) {
	d, e := h.service.GetDataset(r.Context(), r.PathValue("id"))
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, d)
}
func (h *Handler) createField(w http.ResponseWriter, r *http.Request) {
	var x struct {
		DatasetID string `json:"dataset_id"`
		Name      string `json:"name"`
		DataType  string `json:"data_type"`
		Ordinal   int    `json:"ordinal"`
	}
	if e := decode(r, &x); e != nil {
		writeError(w, e)
		return
	}
	f, e := h.service.CreateField(r.Context(), x.DatasetID, x.Name, x.DataType, x.Ordinal)
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusCreated, f)
}
func (h *Handler) listFields(w http.ResponseWriter, r *http.Request) {
	v, e := h.service.ListFields(r.Context(), r.URL.Query().Get("dataset_id"))
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": v, "count": len(v)})
}
func (h *Handler) getField(w http.ResponseWriter, r *http.Request) {
	f, e := h.service.GetField(r.Context(), r.PathValue("id"))
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, f)
}
func (h *Handler) createJob(w http.ResponseWriter, r *http.Request) {
	var x struct {
		Name        string `json:"name"`
		Owner       string `json:"owner"`
		Description string `json:"description"`
	}
	if e := decode(r, &x); e != nil {
		writeError(w, e)
		return
	}
	j, e := h.service.CreateJob(r.Context(), x.Name, x.Owner, x.Description)
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusCreated, j)
}
func (h *Handler) listJobs(w http.ResponseWriter, r *http.Request) {
	v, e := h.service.ListJobs(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": v, "count": len(v)})
}
func (h *Handler) submitBatch(w http.ResponseWriter, r *http.Request) {
	var x domainImport
	if e := decode(r, &x); e != nil {
		writeError(w, e)
		return
	}
	key := r.Header.Get("Idempotency-Key")
	b, replayed, e := h.service.SubmitImport(r.Context(), key, x.toDomain())
	if e != nil {
		writeError(w, e)
		return
	}
	if replayed {
		w.Header().Set("X-Idempotent-Replay", "true")
	}
	h.metrics.Import()
	status := http.StatusAccepted
	if replayed {
		status = http.StatusOK
	}
	writeJSON(w, status, b)
}

type domainImport struct {
	Edges  []importEdge `json:"edges"`
	Source string       `json:"source"`
}
type importEdge struct {
	FromID     string  `json:"from_id"`
	FromType   string  `json:"from_type"`
	ToID       string  `json:"to_id"`
	ToType     string  `json:"to_type"`
	Source     string  `json:"source"`
	Version    string  `json:"version"`
	Confidence float64 `json:"confidence"`
}

func (x domainImport) toDomain() domain.ImportRequest {
	out := domain.ImportRequest{Source: x.Source, Edges: make([]domain.ImportEdge, 0, len(x.Edges))}
	for _, e := range x.Edges {
		out.Edges = append(out.Edges, domain.ImportEdge{FromID: e.FromID, FromType: domain.NodeType(strings.ToLower(e.FromType)), ToID: e.ToID, ToType: domain.NodeType(strings.ToLower(e.ToType)), Source: e.Source, Version: e.Version, Confidence: e.Confidence})
	}
	return out
}
func (h *Handler) getBatch(w http.ResponseWriter, r *http.Request) {
	b, e := h.service.GetBatch(r.Context(), r.PathValue("id"))
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, b)
}
func (h *Handler) impact(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	depth := parseInt(q.Get("depth"), 5)
	page := parseInt(q.Get("page"), 1)
	size := parseInt(q.Get("page_size"), 100)
	dir := domain.Direction(strings.ToLower(q.Get("direction")))
	if dir == "" {
		dir = domain.DirectionDownstream
	}
	v, e := h.service.Traverse(r.Context(), domain.ImpactOptions{RootID: q.Get("root_id"), Direction: dir, Depth: depth, Page: page, PageSize: size})
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, v)
}
func parseInt(s string, d int) int {
	if s == "" {
		return d
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return d
		}
		n = n*10 + int(r-'0')
		if n > 100000 {
			return d
		}
	}
	return n
}
func (h *Handler) orphans(w http.ResponseWriter, r *http.Request) {
	g, e := h.service.BuildGraph(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	v := g.Orphans()
	writeJSON(w, http.StatusOK, map[string]any{"items": v, "count": len(v)})
}

func (h *Handler) cycles(w http.ResponseWriter, r *http.Request) {
	v, e := h.service.GraphCycles(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": v, "count": len(v)})
}

func (h *Handler) topology(w http.ResponseWriter, r *http.Request) {
	v, e := h.service.GraphTopology(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (h *Handler) components(w http.ResponseWriter, r *http.Request) {
	v, e := h.service.GraphComponents(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": v, "count": len(v)})
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	v, e := h.service.GraphSummary(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, v)
}
func (h *Handler) edges(w http.ResponseWriter, r *http.Request) {
	v, e := h.service.ListEdges(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": v, "count": len(v)})
}

func (h *Handler) filterEdges(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	offset := parseInt(q.Get("offset"), 0)
	limit := parseInt(q.Get("limit"), 100)
	v, more, e := h.service.FilterEdges(r.Context(), application.EdgeFilter{Source: q.Get("source"), Version: q.Get("version"), FromID: q.Get("from_id"), ToID: q.Get("to_id"), Offset: offset, Limit: limit})
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": v, "has_more": more, "offset": offset, "limit": limit})
}
func (h *Handler) snapshot(w http.ResponseWriter, r *http.Request) {
	var x struct {
		Name string `json:"name"`
	}
	if e := decode(r, &x); e != nil {
		writeError(w, e)
		return
	}
	v, e := h.service.CreateSnapshot(r.Context(), x.Name)
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}
func (h *Handler) snapshots(w http.ResponseWriter, r *http.Request) {
	v, e := h.service.ListSnapshots(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": v, "count": len(v)})
}
