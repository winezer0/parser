package basetypes

import (
	"strings"
	"testing"
)

func TestToNodeScopeRoundTrip(t *testing.T) {
	argCount := ExactArity(2)
	original := ToNode{
		NodeKind:   KindMethod,
		Name:       "Run",
		FilePath:   "services/order/main.go",
		StartLine:  12,
		StartCol:   3,
		ScopeID:    "scope-order",
		ArgCount:   &argCount,
		IsResolved: true,
	}

	id := original.ToNodeID()
	parsed := ParseUnifiedNodeID(id)
	if parsed.ScopeID != original.ScopeID {
		t.Fatalf("ScopeID = %q, want %q", parsed.ScopeID, original.ScopeID)
	}
	if parsed.ToNodeID() != id {
		t.Fatalf("round-trip ID = %q, want %q", parsed.ToNodeID(), id)
	}
}

func TestNodeIDIncludesScope(t *testing.T) {
	node := &Node{
		Kind:      KindFunction,
		Name:      "Run",
		FilePath:  "services/order/main.go",
		StartLine: 12,
		StartCol:  3,
		ScopeID:   "scope-order",
	}

	id := node.InitID()
	parsed := ParseUnifiedNodeID(id)
	if parsed.ScopeID != "scope-order" || strings.Contains(id, "RepoPrefix:") || strings.Contains(id, "WorkspaceID:") || strings.Contains(id, "ProjectID:") {
		t.Fatalf("scope was not encoded: %q", id)
	}
}
