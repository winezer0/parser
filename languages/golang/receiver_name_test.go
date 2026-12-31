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
		target := result.EdgeTargetIdentity(edge)
		if target.Method == "QueryContext" {
			if got := edge.Meta[basetypes.MetaReceiver]; got != "db" {
				t.Fatalf("receiver metadata = %v, want db", got)
			}
			return
		}
	}
	t.Fatal("QueryContext call edge not found")
}

// TestGoMethodBeforeTypeUsesPublishedOwner verifies exact ownership across declaration order.
func TestGoMethodBeforeTypeUsesPublishedOwner(t *testing.T) {
	extractor := NewGoExtractor()
	defer extractor.Close()
	result, err := extractor.Extract("receiver.go", []byte(`package sample
func (c *Container) value(x int) int { return x }
type Container struct { label string }
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer result.Tree.Release()
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeMemberOf {
			continue
		}
		method, owner := result.NodeByID(edge.From), result.NodeByID(edge.To)
		if method != nil && method.Name == "value" {
			if owner == nil || owner.Kind != basetypes.KindType || owner.Name != "Container" || owner.StartLine != 3 {
				t.Fatalf("unexpected method owner: %v", owner)
			}
			if method.ArgCount == nil || method.ArgCount.String() != "1" {
				t.Fatalf("unexpected method arity: %v", method.ArgCount)
			}
			return
		}
	}
	t.Fatal("missing method ownership")
}
