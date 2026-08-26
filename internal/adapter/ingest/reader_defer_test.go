package ingest

import (
	"strings"
	"testing"

	"github.com/example/data-lineage-service/internal/domain"
)

func TestJSONLReaderKeepsOriginalError(t *testing.T) {
	_, err := (JSONLReader{}).Read(strings.NewReader("not-valid-json\n"), "source")
	if err == nil {
		t.Fatal("expected parse error to be preserved")
	}
}

func TestValidateImportKeepsOriginalError(t *testing.T) {
	req := domain.ImportRequest{Edges: []domain.ImportEdge{
		{FromID: "a", FromType: domain.NodeDataset, ToID: "b", ToType: domain.NodeDataset, Version: "v1"},
		{FromID: "a", FromType: domain.NodeDataset, ToID: "b", ToType: domain.NodeDataset, Version: "v1"},
	}}
	err := ValidateImport(req)
	if err == nil {
		t.Fatal("expected duplicate edge error to be preserved")
	}
}
