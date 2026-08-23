package graphrelations

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestDeduplicatePersistedEdgesUsesStorageIdentity(t *testing.T) {
	edges := []*basetypes.Edge{
		{From: "caller", To: "callee", Kind: basetypes.EdgeCalls, SourceFile: "a.go", Line: 10, Origin: basetypes.OriginTextMatched},
		{From: "caller", To: "callee", Kind: basetypes.EdgeCalls, SourceFile: "a.go", Line: 10, Origin: basetypes.OriginASTResolved},
		{From: "caller", To: "callee", Kind: basetypes.EdgeCalls, SourceFile: "a.go", Line: 11, Origin: basetypes.OriginTextMatched},
	}

	got := DeduplicatePersistedEdges(edges)
	if len(got) != 2 {
		t.Fatalf("edge count = %d, want 2", len(got))
	}
	if got[0].Origin != basetypes.OriginASTResolved {
		t.Fatalf("duplicate evidence was not merged: %#v", got[0])
	}
	if got[1].Line != 11 {
		t.Fatalf("different source locations must remain distinct: %#v", got)
	}
}

func TestDeduplicatePersistedEdgesNormalizesBeforeKeying(t *testing.T) {
	edges := []*basetypes.Edge{
		{From: "caller", To: "callee", Kind: basetypes.EdgeCalls, SourceFile: " a.go ", Line: -1},
		{From: "caller", To: "callee", Kind: basetypes.EdgeCalls, SourceFile: "a.go", Line: 0},
	}

	got := DeduplicatePersistedEdges(edges)
	if len(got) != 1 {
		t.Fatalf("normalized duplicate count = %d, want 1", len(got))
	}
	if got[0].SourceFile != "a.go" || got[0].Line != 0 {
		t.Fatalf("edge location was not normalized: %#v", got[0])
	}
}
