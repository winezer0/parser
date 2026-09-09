package basetypes

import (
	"encoding/json"
	"errors"
	"testing"
)

// TestNormalizeDeclarationAccess verifies language modifiers become explicit access scopes.
func TestNormalizeDeclarationAccess(t *testing.T) {
	tests := []struct {
		name, language, visibility, owner, root string
		scope                                   AccessBoundaryScope
		exported                                any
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
			var gotScope AccessBoundaryScope
			gotRoot := ""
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
	declaration.Grants = []AccessGrant{{Identity: "tests", Origin: AccessGrantOriginDeclaration}, {Identity: "tests", Origin: AccessGrantOriginDeclaration}, {Identity: " "}}
	AppendAccessBoundary(node, declaration)
	declaration.Grants = []AccessGrant{{Identity: "tools", Origin: AccessGrantOriginConfiguration}}
	AppendAccessBoundary(node, declaration)
	AppendAccessBoundary(node, container)
	boundaries := AccessBoundaries(node)
	if len(boundaries) != 2 || boundaries[0].Scope != declaration.Scope || len(boundaries[0].Grants) != 2 || boundaries[0].Grants[0].Identity != "tests" || boundaries[0].Grants[0].Origin != AccessGrantOriginDeclaration || boundaries[0].Grants[1].Identity != "tools" || boundaries[1].Root != container.Root {
		t.Fatalf("boundaries = %#v", boundaries)
	}
	boundaries[0].Scope = AccessScopeFile
	if AccessBoundaries(node)[0].Scope != AccessScopePackage {
		t.Fatal("AccessBoundaries returned shared storage")
	}
}

// TestAccessBoundariesStructuredFacts verifies structured grants are defensive copies.
func TestAccessBoundariesDecodeSerializedFacts(t *testing.T) {
	node := &Node{AccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeAssembly, Identity: "service", Origin: AccessBoundaryOriginDeclaration, Grants: []AccessGrant{{Identity: "tests", Origin: AccessGrantOriginDeclaration}, {Identity: "tools", Origin: AccessGrantOriginConfiguration}}}}}
	boundaries := AccessBoundaries(node)
	if len(boundaries) != 1 || boundaries[0].Scope != AccessScopeAssembly || boundaries[0].Identity != "service" || len(boundaries[0].Grants) != 2 || boundaries[0].Grants[1].Identity != "tools" {
		t.Fatalf("boundaries = %#v", boundaries)
	}
	boundaries[0].Grants[0].Identity = "mutated"
	if AccessBoundaries(node)[0].Grants[0].Identity != "tests" {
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
	node := &Node{AccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeFile}}}
	SetAccessBoundaries(node, nil)
	if len(node.AccessBoundaries) != 0 {
		t.Fatal("empty boundaries were not removed")
	}
}

func TestAccessBoundaryStateAndFingerprint(t *testing.T) {
	node := &Node{AccessBoundaryState: AccessBoundaryStateComplete, AccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeProject, Identity: "project", Origin: AccessBoundaryOriginDeclaration, Grants: []AccessGrant{{Identity: "friend", Origin: AccessGrantOriginConfiguration}}}}}
	first := AccessBoundaryFingerprint(node)
	ordered := &Node{AccessBoundaryState: AccessBoundaryStateComplete, AccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeProject, Identity: "project", Origin: AccessBoundaryOriginDeclaration, Grants: []AccessGrant{{Identity: "friend", Origin: AccessGrantOriginConfiguration}}}}}
	if first != AccessBoundaryFingerprint(ordered) {
		t.Fatal("equivalent boundary facts produced different fingerprints")
	}
	node.AccessBoundaries[0].Grants = []AccessGrant{{Identity: "friend", Origin: AccessGrantOriginDeclaration}}
	if first == AccessBoundaryFingerprint(node) {
		t.Fatal("grant provenance did not change access fingerprint")
	}
	data, err := json.Marshal(&Node{})
	if err != nil {
		t.Fatal(err)
	}
	var decoded Node
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.AccessBoundaryState != AccessBoundaryStateUnknown {
		t.Fatalf("missing state = %q, want unknown", decoded.AccessBoundaryState)
	}
}

func TestValidateIndexedAccessBoundariesRejectsIncompleteCompleteFacts(t *testing.T) {
	node := &Node{AccessBoundaryState: AccessBoundaryStateComplete, AccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeAssembly, Origin: AccessBoundaryOriginDeclaration}}}
	if err := ValidateIndexedAccessBoundaries(node); err == nil || !errors.Is(err, ErrAccessBoundaryIdentityIncomplete) {
		t.Fatal("complete boundary with missing identity was accepted")
	}
	node.AccessBoundaryState = AccessBoundaryStateIncomplete
	if err := ValidateIndexedAccessBoundaries(node); err != nil {
		t.Fatalf("incomplete boundary rejected: %v", err)
	}
}

func TestAccessBoundaryErrorsAreClassifiable(t *testing.T) {
	if err := NormalizeAccessBoundaries(nil); !errors.Is(err, ErrAccessBoundaryInvalid) {
		t.Fatalf("nil normalization error = %v", err)
	}
	invalidState := &Node{AccessBoundaryState: AccessBoundaryStateComplete}
	if err := ValidateParsedAccessBoundaries(invalidState); !errors.Is(err, ErrAccessBoundaryStateInvalid) {
		t.Fatalf("parsed state error = %v", err)
	}
	marker := &Node{AccessBoundaryState: AccessBoundaryStateIncomplete, AccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeDirectorySubtree, Root: AccessRootCurrentModule, Identity: "project", Origin: AccessBoundaryOriginDeclaration}}}
	if err := ValidateIndexedAccessBoundaries(marker); !errors.Is(err, ErrAccessBoundaryMarker) {
		t.Fatalf("marker error = %v", err)
	}
}

func TestNormalizeAndValidateAccessBoundaries(t *testing.T) {
	tests := []struct {
		name    string
		node    *Node
		wantErr bool
	}{
		{name: "nil", node: nil, wantErr: true},
		{name: "sort grants", node: &Node{AccessBoundaryState: AccessBoundaryStateComplete, AccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeProject, Identity: "project", Origin: AccessBoundaryOriginDeclaration, Grants: []AccessGrant{{Identity: "z", Origin: AccessGrantOriginConfiguration}, {Identity: "a", Origin: AccessGrantOriginDeclaration}, {Identity: "a", Origin: AccessGrantOriginDeclaration}}}}}, wantErr: false},
		{name: "blank grant", node: &Node{AccessBoundaryState: AccessBoundaryStateComplete, AccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeProject, Identity: "project", Origin: AccessBoundaryOriginDeclaration, Grants: []AccessGrant{{Identity: " ", Origin: AccessGrantOriginDeclaration}}}}}, wantErr: true},
		{name: "invalid scope", node: &Node{AccessBoundaryState: AccessBoundaryStateComplete, AccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeInvalid, Identity: "x", Origin: AccessBoundaryOriginDeclaration}}}, wantErr: true},
		{name: "invalid origin", node: &Node{AccessBoundaryState: AccessBoundaryStateComplete, AccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeProject, Identity: "x", Origin: "bad"}}}, wantErr: true},
		{name: "file grant", node: &Node{AccessBoundaryState: AccessBoundaryStateComplete, AccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeFile, Identity: "x", Origin: AccessBoundaryOriginDeclaration, Grants: []AccessGrant{{Identity: "friend", Origin: AccessGrantOriginDeclaration}}}}}, wantErr: true},
		{name: "invalid grant", node: &Node{AccessBoundaryState: AccessBoundaryStateComplete, AccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeProject, Identity: "x", Origin: AccessBoundaryOriginDeclaration, Grants: []AccessGrant{{Identity: "friend", Origin: "bad"}}}}}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := NormalizeAccessBoundaries(test.node)
			if (err != nil) != test.wantErr {
				t.Fatalf("NormalizeAccessBoundaries() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
	parsed := &Node{AccessBoundaryState: AccessBoundaryStateParsed}
	if err := ValidateParsedAccessBoundaries(nil); err == nil {
		t.Fatal("nil parsed node was accepted")
	}
	if err := ValidateParsedAccessBoundaries(parsed); err != nil {
		t.Fatalf("parsed empty facts rejected: %v", err)
	}
	parsed.AccessBoundaryState = AccessBoundaryStateComplete
	if err := ValidateParsedAccessBoundaries(parsed); err == nil {
		t.Fatal("complete state accepted by parsed validator")
	}
}

func TestAccessBoundaryValidationFailureModes(t *testing.T) {
	if AccessBoundaryFingerprint(nil) != "" {
		t.Fatal("nil fingerprint is not empty")
	}
	cases := []*Node{
		{AccessBoundaryState: AccessBoundaryStateUnknown},
		{AccessBoundaryState: AccessBoundaryStateParsed},
		{AccessBoundaryState: AccessBoundaryStateIncomplete, AccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeProject, Identity: "project", Origin: AccessBoundaryOriginDeclaration}}},
		{AccessBoundaryState: AccessBoundaryStateComplete, AccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeProject, Identity: "project", Origin: AccessBoundaryOriginDeclaration}, {Scope: AccessScopeProject, Identity: "project", Origin: AccessBoundaryOriginDeclaration}}},
		{AccessBoundaryState: AccessBoundaryStateComplete, AccessBoundaries: []AccessBoundaryFact{{Scope: AccessScopeDirectorySubtree, Identity: "project", Origin: AccessBoundaryOriginDeclaration}}},
	}
	for index, node := range cases {
		if err := ValidateIndexedAccessBoundaries(node); err == nil {
			t.Fatalf("case %d was accepted", index)
		}
	}
}

func TestNormalizeAccessBoundaryRootRejectsEscapesAndAbsolutePaths(t *testing.T) {
	tests := []struct {
		value string
		want  string
		err   bool
	}{
		{value: `src\\internal`, want: "src/internal"},
		{value: "./src/./internal", want: "src/internal"},
		{value: "../src", err: true},
		{value: "/workspace/src", err: true},
		{value: "C:/workspace/src", err: true},
		{value: AccessRootCurrentPrefix + "src/../internal", err: true},
		{value: AccessRootCurrentModule, want: AccessRootCurrentModule},
	}
	for _, test := range tests {
		got, err := NormalizeAccessBoundaryRoot(test.value)
		if (err != nil) != test.err || !test.err && got != test.want {
			t.Fatalf("NormalizeAccessBoundaryRoot(%q) = %q, %v; want %q, err=%t", test.value, got, err, test.want, test.err)
		}
	}
}
