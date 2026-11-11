package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestImportedFactoryReceiverKeepsPackageWithLocalTypeCollision prevents local rebinding.
func TestImportedFactoryReceiverKeepsPackageWithLocalTypeCollision(t *testing.T) {
	const source = `package demo
import archive "archive/tar"
type Reader struct{}
func (*Reader) Next() {}
func use() {
 reader := archive.NewReader(nil)
 alias := reader
 alias.Next()
}`
	result, err := NewGoExtractor().Extract("main.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 8 {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.IsResolved || edge.Meta[basetypes.MetaImportPath] != "archive/tar" || edge.Meta[basetypes.MetaReceiverType] != "Reader" {
			t.Fatalf("factory receiver rebound: target=%+v edge=%+v", target, edge)
		}
		return
	}
	t.Fatal("missing factory receiver call")
}
