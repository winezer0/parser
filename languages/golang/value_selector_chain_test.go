package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoValueSelectorChainPreservesCatalogReceiver verifies selector reads retain typed standard-library chains.
func TestGoValueSelectorChainPreservesCatalogReceiver(t *testing.T) {
	const source = `package sample
import web "net/http"
func query(request *web.Request) string {
	lookup := request.URL.Query().Get
	return lookup("name")
}`
	result, err := NewGoExtractor().Extract("selector.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads || edge.Line != 4 || basetypes.ToNodeFromID(edge.To).Name != "Get" {
			continue
		}
		if edge.Meta[basetypes.MetaReceiverPath] != "request.URL.Query()" ||
			edge.Meta[basetypes.MetaReceiverType] != "Values" ||
			edge.Meta[basetypes.MetaImportPath] != "net/url" {
			t.Fatalf("selector chain metadata = %#v", edge.Meta)
		}
		return
	}
	t.Fatalf("missing typed selector read; edges=%#v", result.Edges)
}
