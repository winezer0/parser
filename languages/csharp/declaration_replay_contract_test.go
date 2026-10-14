package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestCSharpDeclarationReplayDoesNotDuplicateFacts preserves stable identities when extraction is replayed.
func TestCSharpDeclarationReplayDoesNotDuplicateFacts(t *testing.T) {
	const source = `namespace Domain {
 class Service {
  public Service() {}
  int field;
  public int Property {get;set;}
  public void Run(int value) {}
 }
}`
	root, src := csharpContractSyntax(t, source, "compilation_unit")
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: root, FilePath: "replay.cs", Language: basetypes.LanguageCSharp, Result: result})
	h := NewCSharpHandler()
	t.Cleanup(func() {
		if err := h.Close(); err != nil {
			t.Error(err)
		}
	})
	ctx := basetypes.NewHandlerCtx()
	h.ExtractNodes(src, em, ctx)
	nodes, edges := len(result.Nodes), len(result.Edges)
	if nodes == 0 || edges == 0 {
		t.Fatal("missing declaration facts")
	}
	h.ExtractNodes(src, em, ctx)
	if len(result.Nodes) != nodes || len(result.Edges) != edges {
		t.Errorf("replayed facts nodes=%d/%d edges=%d/%d", len(result.Nodes), nodes, len(result.Edges), edges)
	}
}
