package basetypes

import "testing"

func TestSupportsRuntime(t *testing.T) {
	tests := []struct {
		name      string
		available RuntimeEnvironment
		required  RuntimeEnvironment
		want      bool
	}{
		{name: "unknown", available: "", required: RuntimeBrowser},
		{name: "exact browser", available: RuntimeBrowser, required: RuntimeBrowser, want: true},
		{name: "wrong runtime", available: RuntimeNode, required: RuntimeBrowser},
		{name: "combined browser", available: RuntimeBrowserNode, required: RuntimeBrowser, want: true},
		{name: "combined node", available: RuntimeBrowserNode, required: RuntimeNode, want: true},
		{name: "empty requirement", available: RuntimeBrowserNode, required: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := SupportsRuntime(test.available, test.required); got != test.want {
				t.Fatalf("SupportsRuntime(%q, %q) = %v, want %v", test.available, test.required, got, test.want)
			}
		})
	}
}

func TestValidRuntimeEnvironment(t *testing.T) {
	for _, environment := range []RuntimeEnvironment{"", RuntimeBrowser, RuntimeNode, RuntimeBrowserNode} {
		if !ValidRuntimeEnvironment(environment) {
			t.Fatalf("valid runtime rejected: %q", environment)
		}
	}
	if ValidRuntimeEnvironment("invalid") {
		t.Fatal("invalid runtime accepted")
	}
}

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

func TestParserContextImportModuleIDUsesCurrentModuleRoot(t *testing.T) {
	pc := &ParserContext{Module: &ModuleContext{
		ModuleName:    "example.com/app",
		WorkspacePkgs: map[string]bool{"example.com/app/internal/service": true},
	}}
	if got := pc.ImportModuleID("example.com/app/internal/service"); got != "example.com/app" {
		t.Fatalf("ImportModuleID() = %q, want current module root", got)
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

func TestApplyParserContextToEdgeDoesNotChangeArgumentMetadata(t *testing.T) {
	e := &Edge{Kind: EdgeArgOf, Meta: map[string]any{MetaArgIndex: 2}}
	ApplyParserContextToEdge(e, nil)
	if e.Meta[MetaArgIndex] != 2 || len(e.Meta) != 1 {
		t.Fatalf("argument metadata changed: %#v", e.Meta)
	}
}

func TestCloneParserContextDeepCopiesNestedMaps(t *testing.T) {
	original := &ParserContext{
		Workspace: &WorkspaceContext{ScopeID: "scope-a"},
		Module: &ModuleContext{
			Dependencies:  map[string]string{"dep": "v1"},
			WorkspacePkgs: map[string]bool{"pkg": true},
			PathAliases:   map[string]string{"@": "src"},
			ImportNames:   ImportNames{ByPath: map[string]string{"dep": "declared"}},
		},
	}
	clone := CloneParserContext(original)
	original.Workspace.ScopeID = "scope-b"
	original.Module.Dependencies["dep"] = "v2"
	original.Module.WorkspacePkgs["pkg"] = false
	original.Module.PathAliases["@"] = "other"
	original.Module.ImportNames.ByPath["dep"] = "changed"
	if clone.Workspace.ScopeID != "scope-a" || clone.Module.Dependencies["dep"] != "v1" ||
		!clone.Module.WorkspacePkgs["pkg"] || clone.Module.PathAliases["@"] != "src" ||
		clone.Module.ImportNames.ByPath["dep"] != "declared" {
		t.Fatalf("clone changed with original: %#v", clone)
	}
}

func TestApplyParserContextToEdgeNeverRewritesTarget(t *testing.T) {
	target := ToNode{NodeKind: KindFunction, Name: "run", IsResolved: false}.ToNodeID()
	edge := &Edge{To: target}
	ApplyParserContextToEdge(edge, &ParserContext{Workspace: &WorkspaceContext{ScopeID: "scope-a"}})
	if edge.To != target {
		t.Fatalf("edge target changed: got %q want %q", edge.To, target)
	}
	if edge.Meta[MetaScopeID] != "scope-a" {
		t.Fatalf("edge context metadata missing: %#v", edge.Meta)
	}
}
