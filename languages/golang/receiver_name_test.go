package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestGoLocalSelectorCallPreservesReceiverName(t *testing.T) {
	result, err := NewGoExtractor().Extract("query.go", []byte(`package p

import "database/sql"

func Query() {
	db, err := sql.Open("driver", "dsn")
	if err != nil { return }
	_, _ = db.QueryContext(nil, "query")
}
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Meta == nil {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Method == "QueryContext" {
			if got := edge.Meta[basetypes.MetaReceiver]; got != "db" {
				t.Fatalf("receiver metadata = %v, want db", got)
			}
			return
		}
	}
	t.Fatal("QueryContext call edge not found")
}
