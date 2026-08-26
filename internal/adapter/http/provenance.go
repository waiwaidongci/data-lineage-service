package httpadapter

import (
	"net/http"
	"strings"
	"time"

	"github.com/example/data-lineage-service/internal/application"
	"github.com/example/data-lineage-service/internal/domain"
)

func (h *Handler) lineagePaths(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	dir := domain.Direction(strings.ToLower(q.Get("direction")))
	if dir == "" {
		dir = domain.DirectionDownstream
	}
	query := domain.PathQuery{
		RootID:    q.Get("root_id"),
		Direction: dir,
		Depth:     parseInt(q.Get("depth"), 5),
		Limit:     parseInt(q.Get("limit"), 100),
	}
	v, e := h.service.LineagePaths(r.Context(), query)
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": v, "count": len(v)})
}

func (h *Handler) materializePaths(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	dir := domain.Direction(strings.ToLower(q.Get("direction")))
	if dir == "" {
		dir = domain.DirectionDownstream
	}
	v, e := h.service.MaterializeAllPaths(r.Context(), dir, parseInt(q.Get("depth"), 5), parseInt(q.Get("limit"), 100))
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": v, "count": len(v)})
}

func (h *Handler) applyRetention(w http.ResponseWriter, r *http.Request) {
	var x struct {
		Keep        int `json:"keep"`
		MaxAgeHours int `json:"max_age_hours"`
	}
	if e := decode(r, &x); e != nil {
		writeError(w, e)
		return
	}
	policy := application.RetentionPolicy{Keep: x.Keep, MaxAge: time.Duration(x.MaxAgeHours) * time.Hour}
	removed, e := h.service.ApplyRetention(r.Context(), policy)
	if e != nil {
		writeError(w, e)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"removed": removed})
}

func (h *Handler) lineageQuality(w http.ResponseWriter, r *http.Request) {
	v, e := h.service.LineageQuality(r.Context())
	if e != nil {
		writeError(w, e)
		return
	}
	v.IndexByID()
	v.CountHealth()
	v.GroupOrphans()
	byHealth := make(map[string]int, len(v.Datasets))
	for _, d := range v.Datasets {
		byHealth[d.Health]++
	}
	writeJSON(w, http.StatusOK, map[string]any{"report": v, "by_health": byHealth})
}
