package metrics

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

type Registry struct {
	requests uint64
	errors   uint64
	imports  uint64
	indexed  uint64
}

var metricNames = []string{"requests", "errors", "imports", "indexed"}

func MetricNames() []string { return append([]string{}, metricNames...) }

func (r *Registry) Request()      { atomic.AddUint64(&r.requests, 1) }
func (r *Registry) Error()        { atomic.AddUint64(&r.errors, 1) }
func (r *Registry) Import()       { atomic.AddUint64(&r.imports, 1) }
func (r *Registry) Indexed(n int) { atomic.AddUint64(&r.indexed, uint64(n)) }
func (r *Registry) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# HELP lineage_http_requests_total HTTP requests handled.\n# TYPE lineage_http_requests_total counter\nlineage_http_requests_total %d\n# HELP lineage_http_errors_total HTTP errors returned.\n# TYPE lineage_http_errors_total counter\nlineage_http_errors_total %d\n# HELP lineage_import_batches_total Import batches accepted.\n# TYPE lineage_import_batches_total counter\nlineage_import_batches_total %d\n# HELP lineage_edges_indexed_total Edges indexed.\n# TYPE lineage_edges_indexed_total counter\nlineage_edges_indexed_total %d\n", atomic.LoadUint64(&r.requests), atomic.LoadUint64(&r.errors), atomic.LoadUint64(&r.imports), atomic.LoadUint64(&r.indexed))
}

func MetricLabels() []string { return append([]string{}, metricNames[:3]...) }
