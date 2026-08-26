package basetypes

import "testing"

func TestParserContextNormalizeImportPath(t *testing.T) {
	pc := &ParserContext{
		Module: &ModuleContext{
			PathAliases: map[string]string{
				"@":      "src",
				"@app":   "src/app",
				"App":    "Src\\App",
				"com":    "src/java/com",
				"@scope": "packages/scope",
			},
		},
	}

	tests := []struct {
		name   string
		input  string
		expect string
	}{
		{name: "exact alias", input: "@app", expect: "src/app"},
		{name: "alias prefix", input: "@app/service/user", expect: "src/app/service/user"},
		{name: "longest alias wins", input: "@scope/core", expect: "packages/scope/core"},
		{name: "php namespace alias", input: "App\\Service\\User", expect: "Src\\App\\Service\\User"},
		{name: "java dotted alias", input: "com.example.User", expect: "src/java/com/example/User"},
		{name: "unknown alias", input: "@lib/service", expect: "@lib/service"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pc.NormalizeImportPath(tt.input); got != tt.expect {
				t.Fatalf("NormalizeImportPath() = %q, want %q", got, tt.expect)
			}
		})
	}
}

func TestParserContextClassifyImportModule(t *testing.T) {
	pc := &ParserContext{
		Module: &ModuleContext{
			Dependencies:  map[string]string{"github.com/acme/lib": "v1.0.0", "serde": "1.0.0"},
			WorkspacePkgs: map[string]bool{"internal/app": true, "com.example": true, "App\\Service": true},
		},
	}

	tests := []struct {
		name   string
		input  string
		expect ModuleClass
	}{
		{name: "workspace package", input: "internal/app", expect: ModuleLocalProject},
		{name: "workspace package prefix", input: "internal/app/service", expect: ModuleLocalProject},
		{name: "workspace dotted package", input: "com/example/User", expect: ModuleLocalProject},
		{name: "workspace php namespace", input: "App\\Service\\User", expect: ModuleLocalProject},
		{name: "dependency", input: "github.com/acme/lib", expect: ModuleDependency},
		{name: "dependency prefix", input: "github.com/acme/lib/subpkg", expect: ModuleDependency},
		{name: "dependency rust prefix", input: "serde::Deserialize", expect: ModuleDependency},
		{name: "unknown import", input: "net/http", expect: ModuleUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pc.ClassifyImportModule(tt.input); got != tt.expect {
				t.Fatalf("ClassifyImportModule() = %d, want %d", got, tt.expect)
			}
		})
	}
}

func TestApplyParserContextFillsOnlyMissingLanguage(t *testing.T) {
	pc := &ParserContext{Module: &ModuleContext{Language: "go", ModuleName: "example.com/app"}}
	node := &Node{}
	ApplyParserContextToNode(node, pc)
	if node.Language != "go" || node.PkgName != "" {
		t.Fatalf("context identity = language %q package %q", node.Language, node.PkgName)
	}

	to := ToNode{}
	ApplyParserContextToToNode(&to, pc)
	if to.Language != "go" || to.PkgName != "" {
		t.Fatalf("context target identity = language %q package %q", to.Language, to.PkgName)
	}

	known := &Node{Language: "rust", PkgName: "existing/pkg"}
	ApplyParserContextToNode(known, pc)
	if known.Language != "rust" || known.PkgName != "existing/pkg" {
		t.Fatalf("context overwrote known identity: language %q package %q", known.Language, known.PkgName)
	}
}

func TestApplyParserContextToNodeUsesStructuredScopeFields(t *testing.T) {
	pc := &ParserContext{Workspace: &WorkspaceContext{
		RepoPrefix: "repo", WorkspaceID: "workspace", ProjectID: "project", ScopeID: "scope",
		Root: "/workspace",
	}}
	node := &Node{}
	ApplyParserContextToNode(node, pc)
	if node.RepoPrefix != "repo" || node.WorkspaceID != "workspace" || node.ProjectID != "project" || node.ScopeID != "scope" {
		t.Fatalf("structured scope fields = %#v", node)
	}
	for _, key := range []string{MetaRepoPrefix, MetaWorkspaceID, MetaProjectID, MetaScopeID} {
		if _, exists := node.Meta[key]; exists {
			t.Fatalf("node Meta unexpectedly contains duplicated scope key %q: %#v", key, node.Meta)
		}
	}
}

func TestApplyParserContextToEdgeNormalizesArgumentPosition(t *testing.T) {
	for _, tc := range []struct {
		name string
		meta map[string]any
		want int
	}{
		{name: "index", meta: map[string]any{MetaArgIndex: 2}, want: 2},
		{name: "position", meta: map[string]any{MetaArgPosition: 3}, want: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := &Edge{Kind: EdgeArgOf, Meta: tc.meta}
			ApplyParserContextToEdge(e, nil)
			if e.Meta[MetaArgIndex] != tc.want || e.Meta[MetaArgPosition] != tc.want {
				t.Fatalf("argument metadata = %#v, want both keys=%d", e.Meta, tc.want)
			}
		})
	}
}
