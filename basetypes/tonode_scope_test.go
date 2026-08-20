package basetypes

import "testing"

func TestToNodeScopeRoundTrip(t *testing.T) {
	argCount := ExactArity(2)
	original := ToNode{
		NodeKind:    KindMethod,
		Name:        "Run",
		FilePath:    "services/order/main.go",
		StartLine:   12,
		StartCol:    3,
		RepoPrefix:  "platform-repo",
		WorkspaceID: "workspace-a",
		ProjectID:   "order-api",
		ArgCount:    &argCount,
		IsResolved:  true,
	}

	id := original.ToNodeID()
	parsed := ParseUnifiedNodeID(id)
	if parsed.WorkspaceID != original.WorkspaceID {
		t.Fatalf("WorkspaceID = %q, want %q", parsed.WorkspaceID, original.WorkspaceID)
	}
	if parsed.ProjectID != original.ProjectID {
		t.Fatalf("ProjectID = %q, want %q", parsed.ProjectID, original.ProjectID)
	}
	if parsed.RepoPrefix != original.RepoPrefix {
		t.Fatalf("RepoPrefix = %q, want %q", parsed.RepoPrefix, original.RepoPrefix)
	}
	if parsed.ToNodeID() != id {
		t.Fatalf("round-trip ID = %q, want %q", parsed.ToNodeID(), id)
	}
}

func TestNodeIDIncludesScope(t *testing.T) {
	node := &Node{
		Kind:        KindFunction,
		Name:        "Run",
		FilePath:    "services/order/main.go",
		StartLine:   12,
		StartCol:    3,
		RepoPrefix:  "platform-repo",
		WorkspaceID: "workspace-a",
		ProjectID:   "order-api",
	}

	id := node.InitID()
	parsed := ParseUnifiedNodeID(id)
	if parsed.WorkspaceID != "workspace-a" || parsed.ProjectID != "order-api" {
		t.Fatalf("scope was not encoded: %q", id)
	}
}
