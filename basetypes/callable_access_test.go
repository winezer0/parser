package basetypes

import "testing"

// TestNormalizeDeclarationAccess verifies language modifiers become explicit access scopes.
func TestNormalizeDeclarationAccess(t *testing.T) {
	tests := []struct {
		name, language, visibility, owner, scope, root string
		exported                                       any
	}{
		{name: "go private method", language: LanguageGo, visibility: VisibilityPrivate, owner: "Service", scope: AccessScopePackage},
		{name: "java package", language: LanguageJava, visibility: VisibilityPackage, scope: AccessScopePackage},
		{name: "java internal", language: LanguageJava, visibility: VisibilityInternal, scope: AccessScopePackage},
		{name: "go internal", language: LanguageGo, visibility: VisibilityInternal, scope: AccessScopePackage},
		{name: "kotlin internal", language: LanguageKotlin, visibility: VisibilityInternal, scope: AccessScopeCompilationModule},
		{name: "csharp internal", language: LanguageCSharp, visibility: VisibilityInternal, scope: AccessScopeAssembly},
		{name: "rust internal", language: LanguageRust, visibility: VisibilityInternal, scope: AccessScopeCrate},
		{name: "csharp private protected", language: LanguageCSharp, visibility: VisibilityPrivateProtected, scope: AccessScopeAssembly},
		{name: "c file private", language: LanguageC, visibility: VisibilityPrivate, scope: AccessScopeFile},
		{name: "cpp file private", language: LanguageCpp, visibility: VisibilityPrivate, scope: AccessScopeFile},
		{name: "kotlin file private", language: LanguageKotlin, visibility: VisibilityPrivate, scope: AccessScopeFile},
		{name: "csharp member private", language: LanguageCSharp, visibility: VisibilityPrivate, owner: "Service"},
		{name: "rust private", language: LanguageRust, visibility: VisibilityPrivate, scope: AccessScopeDirectorySubtree, root: AccessRootCurrentModule},
		{name: "javascript unexported", language: LanguageJavaScript, exported: false, scope: AccessScopeModule},
		{name: "typescript exported", language: LanguageTypeScript, exported: true},
		{name: "public unrestricted", language: LanguagePython, visibility: VisibilityPublic},
		{name: "unknown internal", language: LanguagePython, visibility: VisibilityInternal},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			node := &Node{Language: test.language, TypeName: test.owner, FilePath: "src/service.ext", Meta: map[string]any{MetaVisibility: test.visibility}}
			if test.exported != nil {
				node.Meta[MetaIsExported] = test.exported
			}
			NormalizeDeclarationAccess(node)
			boundaries := AccessBoundaries(node)
			gotScope, gotRoot := "", ""
			if len(boundaries) == 1 {
				gotScope, gotRoot = boundaries[0].Scope, boundaries[0].Root
			}
			if gotScope != test.scope || gotRoot != test.root {
				t.Fatalf("access metadata = (%q, %q), want (%q, %q)", gotScope, gotRoot, test.scope, test.root)
			}
		})
	}
}

// TestAccessBoundariesPreserveIndependentFacts verifies append, deduplication, and defensive reads.
func TestAccessBoundariesPreserveIndependentFacts(t *testing.T) {
	node := &Node{}
	declaration := AccessBoundaryFact{Scope: AccessScopePackage, Origin: AccessBoundaryOriginDeclaration}
	container := AccessBoundaryFact{Scope: AccessScopeDirectorySubtree, Root: "src", Origin: AccessBoundaryOriginContainer}
	AppendAccessBoundary(node, declaration)
	AppendAccessBoundary(node, declaration)
	declaration.FriendIdentities = []string{"tests", "tests", " "}
	AppendAccessBoundary(node, declaration)
	declaration.FriendIdentities = []string{"tools"}
	AppendAccessBoundary(node, declaration)
	AppendAccessBoundary(node, container)
	boundaries := AccessBoundaries(node)
	if len(boundaries) != 2 || boundaries[0].Scope != declaration.Scope || len(boundaries[0].FriendIdentities) != 2 || boundaries[0].FriendIdentities[0] != "tests" || boundaries[0].FriendIdentities[1] != "tools" || boundaries[1].Root != container.Root {
		t.Fatalf("boundaries = %#v", boundaries)
	}
	boundaries[0].Scope = AccessScopeFile
	if AccessBoundaries(node)[0].Scope != AccessScopePackage {
		t.Fatal("AccessBoundaries returned shared storage")
	}
}

// TestAccessBoundariesRejectMalformedSerializedFacts verifies corrupt metadata cannot widen access.
func TestAccessBoundariesRejectMalformedSerializedFacts(t *testing.T) {
	node := &Node{Meta: map[string]any{MetaAccessBoundaries: []any{map[string]any{"scope": AccessScopeProject}, "broken"}}}
	boundaries := AccessBoundaries(node)
	if len(boundaries) != 2 || boundaries[0].Scope != AccessScopeInvalid || boundaries[1].Scope != AccessScopeInvalid {
		t.Fatalf("boundaries = %#v", boundaries)
	}
}

// TestAccessBoundariesDecodeSerializedFacts verifies JSON-shaped metadata is normalized.
func TestAccessBoundariesDecodeSerializedFacts(t *testing.T) {
	node := &Node{Meta: map[string]any{
		MetaAccessBoundaries: []any{
			map[string]any{
				"scope": AccessScopeAssembly, "identity": "service", "origin": AccessBoundaryOriginDeclaration,
				"friend_identities": []any{"tests", 7, "tools"},
			},
		},
	}}
	boundaries := AccessBoundaries(node)
	if len(boundaries) != 1 || boundaries[0].Scope != AccessScopeAssembly || boundaries[0].Identity != "service" || len(boundaries[0].FriendIdentities) != 2 || boundaries[0].FriendIdentities[1] != "tools" {
		t.Fatalf("boundaries = %#v", boundaries)
	}
	boundaries[0].FriendIdentities[0] = "mutated"
	if AccessBoundaries(node)[0].FriendIdentities[0] != "tests" {
		t.Fatal("serialized friend identities shared storage")
	}
}

// TestAccessBoundaryNilOperations verifies optional boundary metadata is safe.
func TestAccessBoundaryNilOperations(t *testing.T) {
	NormalizeDeclarationAccess(nil)
	SetAccessBoundaries(nil, nil)
	AppendAccessBoundary(nil, AccessBoundaryFact{Scope: AccessScopeFile})
	if AccessBoundaries(nil) != nil {
		t.Fatal("nil node returned boundaries")
	}
	node := &Node{Meta: map[string]any{MetaAccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeFile}}}}
	SetAccessBoundaries(node, nil)
	if _, exists := node.Meta[MetaAccessBoundaries]; exists {
		t.Fatal("empty boundaries were not removed")
	}
}
