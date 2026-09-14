package annotations

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestEmitAnnotationEdgeCreatesResolvedNode(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "app.py", FileID: "file-id", Language: basetypes.LanguagePython, Result: result})
	fromID := basetypes.ToNode{
		NodeKind:   basetypes.KindFunction,
		Name:       "run",
		FilePath:   "app.py",
		StartLine:  3,
		Language:   basetypes.LanguagePython,
		IsResolved: true,
	}.ToNodeID()

	EmitAnnotationEdge(fromID, basetypes.LanguagePython, "abstractmethod", "", 3, em, nil)

	if len(result.Nodes) != 1 {
		t.Fatalf("expected one annotation node, got %d", len(result.Nodes))
	}
	nodeID := result.Nodes[0].ID
	if !basetypes.IsResolvedTarget(nodeID) {
		t.Fatalf("expected resolved annotation node ID, got %s", nodeID)
	}
	if len(result.Edges) != 1 || result.Edges[0].To != nodeID {
		t.Fatalf("expected annotated edge to target annotation node, got %#v", result.Edges)
	}
}
