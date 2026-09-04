package basetypes

import "testing"

// TestNodeIDConsistency verifies that identical structured nodes generate stable IDs
// and that the ID can be reconstructed through ToNode.
func TestNodeIDConsistency(t *testing.T) {
	argCount := ExactArity(2)
	first := &Node{Kind: KindMethod, Name: "Run", QualName: "pkg.Worker.Run", FilePath: "pkg/worker.go", StartLine: 7, StartCol: 3, Language: LanguageGo, PkgName: "pkg", TypeName: "Worker", ScopeID: "scope-1", ArgCount: &argCount}
	second := *first
	firstID := first.InitNodeID()
	secondID := second.InitNodeID()
	if firstID != secondID {
		t.Fatalf("equal nodes generated different IDs: %q != %q", firstID, secondID)
	}
	parsed := ToNodeFromID(firstID)
	if parsed.ToNodeID() != firstID {
		t.Fatalf("Node ID round trip changed: %q != %q", parsed.ToNodeID(), firstID)
	}
}

func TestNodeIDRecomputesAfterIdentityChange(t *testing.T) {
	node := &Node{
		Kind:      KindFunction,
		Name:      "Run",
		FilePath:  "main.go",
		StartLine: 1,
		Language:  LanguageGo,
		ScopeID:   "scope-a",
	}
	first := node.InitNodeID()
	node.Name = "Serve"
	second := node.InitNodeID()
	if first == second {
		t.Fatalf("NodeID returned stale ID after identity change: %q", second)
	}
	if got := ToNodeFromID(second).Name; got != "Serve" {
		t.Fatalf("recomputed NodeID name = %q, want Serve", got)
	}
}

func TestValidateCanonicalNodeIDsRejectsUnresolvedOrMismatchedNodes(t *testing.T) {
	valid := &Node{Kind: KindFunction, Name: "Run", FilePath: "main.go", StartLine: 1, Language: LanguageGo}
	valid.InitNodeID()
	if err := ValidateCanonicalNodeIDs(&ExtractionResult{Nodes: []*Node{valid}}); err != nil {
		t.Fatalf("valid canonical node rejected: %v", err)
	}

	unresolved := &Node{ID: (ToNode{NodeKind: KindFunction, Name: "Missing"}).ToNodeID(), Kind: KindFunction, Name: "Missing"}
	if err := ValidateCanonicalNodeIDs(&ExtractionResult{Nodes: []*Node{unresolved}}); err == nil {
		t.Fatal("unresolved node ID accepted as persisted node")
	}

	valid.ID = "NODE::stale"
	if err := ValidateCanonicalNodeIDs(&ExtractionResult{Nodes: []*Node{valid}}); err == nil {
		t.Fatal("stale node ID accepted")
	}
}

// TestNodeIDCollisionDimensions verifies that changes in key identity dimensions do not cause ID collisions.
func TestNodeIDCollisionDimensions(t *testing.T) {
	tests := []struct {
		name string
		node Node
	}{
		{name: "base", node: Node{Kind: KindFunction, Name: "Run", FilePath: "a.go", StartLine: 2, StartCol: 1, Language: LanguageGo, ScopeID: "scope-a"}},
		{name: "column", node: Node{Kind: KindFunction, Name: "Run", FilePath: "a.go", StartLine: 2, StartCol: 2, Language: LanguageGo, ScopeID: "scope-a"}},
		{name: "kind", node: Node{Kind: KindMethod, Name: "Run", FilePath: "a.go", StartLine: 2, StartCol: 1, Language: LanguageGo, ScopeID: "scope-a"}},
		{name: "file", node: Node{Kind: KindFunction, Name: "Run", FilePath: "b.go", StartLine: 2, StartCol: 1, Language: LanguageGo, ScopeID: "scope-a"}},
		{name: "scope", node: Node{Kind: KindFunction, Name: "Run", FilePath: "a.go", StartLine: 2, StartCol: 1, Language: LanguageGo, ScopeID: "scope-b"}},
	}
	seen := make(map[string]string, len(tests))
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			id := test.node.InitNodeID()
			if previous, exists := seen[id]; exists {
				t.Fatalf("Node ID collision between %s and %s: %q", previous, test.name, id)
			}
			seen[id] = test.name
		})
	}
}
