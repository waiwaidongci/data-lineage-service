package httpadapter

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/example/data-lineage-service/internal/domain"
)

func TestWriteErrorMapsNotFoundSentinel(t *testing.T) {
	w := httptest.NewRecorder()
	writeError(w, fmt.Errorf("load: %w", domain.ErrNotFound))
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestWriteErrorMapsBatchFailedSentinel(t *testing.T) {
	w := httptest.NewRecorder()
	writeError(w, fmt.Errorf("index: %w", domain.ErrBatchFailed))
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", w.Code)
	}
}
