package basetypes

import "testing"

// TestNodeIDConsistency verifies that identical structured nodes generate stable IDs
// and that the ID can be reconstructed through ToNode.
func TestNodeIDConsistency(t *testing.T) {
	argCount := ExactArity(2)
	first := &Node{Kind: KindMethod, Name: "Run", QualName: "pkg.Worker.Run", FilePath: "pkg/worker.go", StartLine: 7, StartCol: 3, Language: LanguageGo, PkgName: "pkg", TypeName: "Worker", RepoPrefix: "repo", WorkspaceID: "ws", ProjectID: "project", ArgCount: &argCount}
	second := *first
	firstID := first.InitID()
	secondID := second.InitID()
	if firstID != secondID {
		t.Fatalf("equal nodes generated different IDs: %q != %q", firstID, secondID)
	}
	parsed := ParseUnifiedNodeID(firstID)
	if parsed.ToNodeID() != firstID {
		t.Fatalf("Node ID round trip changed: %q != %q", parsed.ToNodeID(), firstID)
	}
}

// TestNodeIDCollisionDimensions verifies that changes in key identity dimensions do not cause ID collisions.
func TestNodeIDCollisionDimensions(t *testing.T) {
	tests := []struct {
		name string
		node Node
	}{
		{name: "base", node: Node{Kind: KindFunction, Name: "Run", FilePath: "a.go", StartLine: 2, StartCol: 1, Language: LanguageGo, RepoPrefix: "repo-a"}},
		{name: "column", node: Node{Kind: KindFunction, Name: "Run", FilePath: "a.go", StartLine: 2, StartCol: 2, Language: LanguageGo, RepoPrefix: "repo-a"}},
		{name: "kind", node: Node{Kind: KindMethod, Name: "Run", FilePath: "a.go", StartLine: 2, StartCol: 1, Language: LanguageGo, RepoPrefix: "repo-a"}},
		{name: "file", node: Node{Kind: KindFunction, Name: "Run", FilePath: "b.go", StartLine: 2, StartCol: 1, Language: LanguageGo, RepoPrefix: "repo-a"}},
		{name: "repository", node: Node{Kind: KindFunction, Name: "Run", FilePath: "a.go", StartLine: 2, StartCol: 1, Language: LanguageGo, RepoPrefix: "repo-b"}},
	}
	seen := make(map[string]string, len(tests))
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			id := test.node.InitID()
			if previous, exists := seen[id]; exists {
				t.Fatalf("Node ID collision between %s and %s: %q", previous, test.name, id)
			}
			seen[id] = test.name
		})
	}
}
