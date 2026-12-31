package basetypes

import "testing"

// TestNodeIDConsistency verifies that identical structured nodes generate stable IDs
// and that the ID matches the structured ToNode.
func TestNodeIDConsistency(t *testing.T) {
	argCount := ExactArity(2)
	first := &Node{Kind: KindMethod, Name: "Run", QualName: "pkg.Worker.Run", FilePath: "pkg/worker.go", StartLine: 7, StartCol: 3, Language: LanguageGo, PkgName: "pkg", TypeName: "Worker", ScopeID: "scope-1", ArgCount: &argCount}
	second := *first
	firstID := first.InitNodeID()
	secondID := second.InitNodeID()
	if firstID != secondID {
		t.Fatalf("equal nodes generated different IDs: %q != %q", firstID, secondID)
	}
	if !first.HasNativeIdentity() || first.IdentityTarget().ToNodeID() != firstID {
		t.Fatalf("node ID does not match its structured identity: %q", firstID)
	}
	if got := ToNodeFromID(firstID); got.ID != "" {
		t.Fatalf("native ID unexpectedly decoded into a node: %+v", got)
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
	if want := node.IdentityTarget().NativeNodeID(); second != want {
		t.Fatalf("recomputed NodeID = %q, want %q", second, want)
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

// TestPersistedNodeIdentityMatchesToNodeEncoding locks the persisted-node adapter
// to the native ToNode codec.
func TestPersistedNodeIdentityMatchesToNodeEncoding(t *testing.T) {
	argCount := ExactArity(2)
	node := &Node{
		Kind:        KindMethod,
		Name:        "Run",
		QualName:    "pkg.Worker.Run",
		PkgName:     "pkg",
		TypeName:    "Worker",
		FilePath:    "pkg/worker.go",
		StartLine:   7,
		StartCol:    3,
		Language:    LanguageGo,
		Ecosys:      "go",
		Version:     "v1.2.3",
		ScopeID:     "scope-1",
		SystemLayer: SystemLayerStdlib,
		ArgCount:    &argCount,
	}
	want := ToNode{
		NodeKind:    node.Kind,
		Name:        node.Name,
		QualName:    node.QualName,
		PkgName:     node.PkgName,
		TypeName:    node.TypeName,
		FilePath:    node.FilePath,
		StartLine:   node.StartLine,
		StartCol:    node.StartCol,
		Language:    node.Language,
		Ecosys:      node.Ecosys,
		Version:     node.Version,
		ScopeID:     node.ScopeID,
		SystemLayer: node.SystemLayer,
		ArgCount:    node.ArgCount,
		IsResolved:  true,
	}.ToNodeID()

	if got := node.InitNodeID(); got != want {
		t.Fatalf("persisted node ID = %q, want ToNode encoding %q", got, want)
	}
	if !node.HasNativeIdentity() || !node.IdentityTarget().IsResolved {
		t.Fatalf("persisted node ID is not resolved: %q", node.ID)
	}
}

// TestUnresolvedTargetIDRemainsUnresolved locks unresolved edge-target encoding.
func TestUnresolvedTargetIDRemainsUnresolved(t *testing.T) {
	target := ToNode{NodeKind: KindFunction, Name: "Missing", Language: LanguageGo}
	edge := &Edge{Kind: EdgeCalls}
	edge.SetTarget(target)
	parsed, ok := edge.UnresolvedTargetInfo()
	if !ok || parsed.IsResolved || parsed.ID != target.NativeNodeID() {
		t.Fatalf("unresolved target changed state: %+v", parsed)
	}
	if got := parsed.ToNodeID(); got != edge.To {
		t.Fatalf("unresolved target round trip = %q, want %q", got, edge.To)
	}
	historical := target.InitToNodeID()
	if got := ToNodeFromID(historical).ToNodeID(); got != historical {
		t.Fatalf("historical target round trip = %q, want %q", got, historical)
	}
}
