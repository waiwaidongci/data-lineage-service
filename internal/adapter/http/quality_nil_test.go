package httpadapter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/example/data-lineage-service/internal/application"
	"github.com/example/data-lineage-service/internal/domain"
	"github.com/example/data-lineage-service/internal/infrastructure/clock"
	"github.com/example/data-lineage-service/internal/infrastructure/logging"
	"github.com/example/data-lineage-service/internal/infrastructure/memory"
	"github.com/example/data-lineage-service/internal/infrastructure/metrics"
)

func TestLineageQualityHTTPDoesNotPanic(t *testing.T) {
	repo := memory.NewRepository()
	ids := &clock.IDs{}
	ctx := context.Background()
	now := clock.Real{}.Now()
	ns := domain.Namespace{ID: ids.NewID("ns"), Name: "warehouse", CreatedAt: now}
	if err := repo.CreateNamespace(ctx, ns); err != nil {
		t.Fatal(err)
	}
	ds := domain.Dataset{ID: ids.NewID("ds"), NamespaceID: ns.ID, Name: "raw_events", Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := repo.CreateDataset(ctx, ds); err != nil {
		t.Fatal(err)
	}
	svc := application.NewService(repo, clock.Real{}, ids, 8)
	handler := NewHandler(svc, &metrics.Registry{}, logging.New("INFO"))
	req := httptest.NewRequest(http.MethodGet, "/v1/lineage/quality", nil)
	rec := httptest.NewRecorder()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("lineageQuality panicked: %v", r)
		}
	}()
	handler.lineageQuality(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d", rec.Code)
	}
}
