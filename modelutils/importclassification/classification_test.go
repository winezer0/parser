package importclassification

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestClassificationMetadataLifecycle(t *testing.T) {
	meta := ApplyMeta(nil, basetypes.ModuleDependency)
	node := &basetypes.Node{Kind: basetypes.KindImport, Meta: meta}
	PromoteNode(node)
	if node.ModuleClass != basetypes.ModuleDependency || node.ResolutionState != basetypes.ResolutionExternal {
		t.Fatalf("classification = (%q, %q)", node.ModuleClass, node.ResolutionState)
	}
	if len(node.Meta) != 0 {
		t.Fatalf("temporary metadata remains: %#v", node.Meta)
	}

	edge := &basetypes.Edge{Kind: basetypes.EdgeImports, Meta: ApplyMeta(nil, basetypes.ModuleLocalProject)}
	ClearMeta(edge)
	if len(edge.Meta) != 0 {
		t.Fatalf("temporary edge metadata remains: %#v", edge.Meta)
	}
}

func TestClassificationMetadataNilInputs(t *testing.T) {
	ClearMeta(nil)
	PromoteNode(nil)
}
