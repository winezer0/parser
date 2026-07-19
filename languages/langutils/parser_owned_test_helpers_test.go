package langutils

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func hasNode(result *basetypes.ExtractionResult, id string, kind basetypes.NodeKind) bool {
	return findNode(result, id, kind) != nil
}

func findNode(result *basetypes.ExtractionResult, id string, kind basetypes.NodeKind) *basetypes.Node {
	for _, node := range result.Nodes {
		if node != nil && node.ID == id && node.Kind == kind {
			return node
		}
	}
	return nil
}

func requireStdNode(t *testing.T, result *basetypes.ExtractionResult, id string, kind basetypes.NodeKind) *basetypes.Node {
	t.Helper()
	node := findNode(result, id, kind)
	if node == nil {
		t.Fatalf("std node missing: %s", id)
	}
	if node.Meta[basetypes.MetaSource] != basetypes.SourceStd {
		t.Fatalf("std node source mismatch: %#v", node.Meta)
	}
	if node.Meta[basetypes.MetaResolverScope] != basetypes.ResolverScopeBuiltin {
		t.Fatalf("std node resolver scope mismatch: %#v", node.Meta)
	}
	return node
}
