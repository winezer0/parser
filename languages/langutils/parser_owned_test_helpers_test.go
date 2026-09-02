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
	if node.ModuleClass != basetypes.ModuleStandardLibrary || node.ResolutionState != basetypes.ResolutionExternal || node.DeclarationOrigin != basetypes.DeclarationSynthetic {
		t.Fatalf("std node classification mismatch: %#v", node)
	}
	return node
}

func requireBuiltinNode(t *testing.T, result *basetypes.ExtractionResult, id string, kind basetypes.NodeKind) *basetypes.Node {
	t.Helper()
	node := requireStdNode(t, result, id, kind)
	if node.PkgName != basetypes.XBuiltinPkgName {
		t.Fatalf("builtin node package mismatch: %#v", node)
	}
	return node
}

func requireSyntheticStdlibNode(t *testing.T, result *basetypes.ExtractionResult, id string, kind basetypes.NodeKind) *basetypes.Node {
	t.Helper()
	node := findNode(result, id, kind)
	if node == nil {
		t.Fatalf("synthetic stdlib node missing: %s", id)
	}
	if node.ModuleClass != basetypes.ModuleStandardLibrary || node.ResolutionState != basetypes.ResolutionExternal || node.DeclarationOrigin != basetypes.DeclarationSynthetic {
		t.Fatalf("synthetic stdlib node classification mismatch: %#v", node)
	}
	if node.PkgName != basetypes.XStdlibPkgName {
		t.Fatalf("synthetic stdlib node package mismatch: %#v", node)
	}
	return node
}
