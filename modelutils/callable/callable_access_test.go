package callable

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestAccessScopesPreserveIndependentFacts verifies append, deduplication, and defensive reads.
func TestAccessScopesPreserveIndependentFacts(t *testing.T) {
	node := &basetypes.Node{}
	declaration := basetypes.AccessScopeFact{Scope: basetypes.AccessScopePackage, Origin: basetypes.AccessScopeOriginDeclaration}
	container := basetypes.AccessScopeFact{Scope: basetypes.AccessScopeDirectorySubtree, Root: "src", Origin: basetypes.AccessScopeOriginContainer}
	AppendAccessScope(node, declaration)
	AppendAccessScope(node, declaration)
	declaration.Grants = []basetypes.AccessGrant{{Identity: "tests", Origin: basetypes.AccessGrantOriginDeclaration}, {Identity: "tests", Origin: basetypes.AccessGrantOriginDeclaration}, {Identity: " "}}
	AppendAccessScope(node, declaration)
	declaration.Grants = []basetypes.AccessGrant{{Identity: "tools", Origin: basetypes.AccessGrantOriginConfiguration}}
	AppendAccessScope(node, declaration)
	AppendAccessScope(node, container)
	boundaries := AccessScopes(node)
	if len(boundaries) != 2 || boundaries[0].Scope != declaration.Scope || len(boundaries[0].Grants) != 2 || boundaries[0].Grants[0].Identity != "tests" || boundaries[0].Grants[0].Origin != basetypes.AccessGrantOriginDeclaration || boundaries[0].Grants[1].Identity != "tools" || boundaries[1].Root != container.Root {
		t.Fatalf("boundaries = %#v", boundaries)
	}
	boundaries[0].Scope = basetypes.AccessScopeFile
	if AccessScopes(node)[0].Scope != basetypes.AccessScopePackage {
		t.Fatal("AccessScopes returned shared storage")
	}
}

// TestAccessScopesStructuredFacts verifies structured grants are defensive copies.
func TestAccessScopesDecodeSerializedFacts(t *testing.T) {
	node := &basetypes.Node{AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeAssembly, Identity: "service", Origin: basetypes.AccessScopeOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: "tests", Origin: basetypes.AccessGrantOriginDeclaration}, {Identity: "tools", Origin: basetypes.AccessGrantOriginConfiguration}}}}}
	boundaries := AccessScopes(node)
	if len(boundaries) != 1 || boundaries[0].Scope != basetypes.AccessScopeAssembly || boundaries[0].Identity != "service" || len(boundaries[0].Grants) != 2 || boundaries[0].Grants[1].Identity != "tools" {
		t.Fatalf("boundaries = %#v", boundaries)
	}
	boundaries[0].Grants[0].Identity = "mutated"
	if AccessScopes(node)[0].Grants[0].Identity != "tests" {
		t.Fatal("serialized friend identities shared storage")
	}
}

// TestAccessScopeNilOperations verifies optional boundary metadata is safe.
func TestAccessScopeNilOperations(t *testing.T) {
	MarkParsedAccessScopes(nil)
	SetAccessScopes(nil, nil)
	AppendAccessScope(nil, basetypes.AccessScopeFact{Scope: basetypes.AccessScopeFile})
	if AccessScopes(nil) != nil {
		t.Fatal("nil node returned boundaries")
	}
	node := &basetypes.Node{AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeFile}}}
	SetAccessScopes(node, nil)
	if len(node.AccessScopes) != 0 {
		t.Fatal("empty boundaries were not removed")
	}
}

func TestAccessScopeStateAndFingerprint(t *testing.T) {
	node := &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateComplete, AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessScopeOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: "friend", Origin: basetypes.AccessGrantOriginConfiguration}}}}}
	first := AccessScopeFingerprint(node)
	ordered := &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateComplete, AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessScopeOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: "friend", Origin: basetypes.AccessGrantOriginConfiguration}}}}}
	if first != AccessScopeFingerprint(ordered) {
		t.Fatal("equivalent boundary facts produced different fingerprints")
	}
	node.AccessScopes[0].Grants = []basetypes.AccessGrant{{Identity: "friend", Origin: basetypes.AccessGrantOriginDeclaration}}
	if first == AccessScopeFingerprint(node) {
		t.Fatal("grant provenance did not change access fingerprint")
	}
	data, err := json.Marshal(&basetypes.Node{})
	if err != nil {
		t.Fatal(err)
	}
	var decoded basetypes.Node
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.AccessScopeState != basetypes.AccessScopeStateUnknown {
		t.Fatalf("missing state = %q, want unknown", decoded.AccessScopeState)
	}
}

func TestValidateIndexedAccessScopesRejectsIncompleteCompleteFacts(t *testing.T) {
	node := &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateComplete, AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeAssembly, Origin: basetypes.AccessScopeOriginDeclaration}}}
	if err := ValidateIndexedAccessScopes(node); err == nil || !errors.Is(err, ErrAccessScopeIdentityIncomplete) {
		t.Fatal("complete boundary with missing identity was accepted")
	}
	node.AccessScopeState = basetypes.AccessScopeStateIncomplete
	if err := ValidateIndexedAccessScopes(node); err != nil {
		t.Fatalf("incomplete boundary rejected: %v", err)
	}
}

func TestAccessScopeErrorsAreClassifiable(t *testing.T) {
	if err := NormalizeAccessScopes(nil); !errors.Is(err, ErrAccessScopeInvalid) {
		t.Fatalf("nil normalization error = %v", err)
	}
	invalidState := &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateComplete}
	if err := ValidateParsedAccessScopes(invalidState); !errors.Is(err, ErrAccessScopeStateInvalid) {
		t.Fatalf("parsed state error = %v", err)
	}
	marker := &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateIncomplete, AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeDirectorySubtree, Root: basetypes.AccessRootCurrentModule, Identity: "project", Origin: basetypes.AccessScopeOriginDeclaration}}}
	if err := ValidateIndexedAccessScopes(marker); !errors.Is(err, ErrAccessScopeMarker) {
		t.Fatalf("marker error = %v", err)
	}
	invalidShape := &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateComplete, AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeInvalid, Identity: "project", Origin: basetypes.AccessScopeOriginDeclaration}}}
	if err := ValidateIndexedAccessScopes(invalidShape); !errors.Is(err, ErrAccessScopeInvalid) {
		t.Fatalf("invalid shape error = %v", err)
	}
	if _, err := NormalizeAccessScopeRoot("../src"); !errors.Is(err, ErrAccessScopeInvalid) {
		t.Fatalf("invalid root error = %v", err)
	}
}

func TestNormalizeAndValidateAccessScopes(t *testing.T) {
	tests := []struct {
		name    string
		node    *basetypes.Node
		wantErr bool
	}{
		{name: "nil", node: nil, wantErr: true},
		{name: "sort grants", node: &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateComplete, AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessScopeOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: "z", Origin: basetypes.AccessGrantOriginConfiguration}, {Identity: "a", Origin: basetypes.AccessGrantOriginDeclaration}, {Identity: "a", Origin: basetypes.AccessGrantOriginDeclaration}}}}}, wantErr: false},
		{name: "blank grant", node: &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateComplete, AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessScopeOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: " ", Origin: basetypes.AccessGrantOriginDeclaration}}}}}, wantErr: true},
		{name: "invalid scope", node: &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateComplete, AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeInvalid, Identity: "x", Origin: basetypes.AccessScopeOriginDeclaration}}}, wantErr: true},
		{name: "invalid origin", node: &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateComplete, AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeProject, Identity: "x", Origin: "bad"}}}, wantErr: true},
		{name: "file grant", node: &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateComplete, AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeFile, Identity: "x", Origin: basetypes.AccessScopeOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: "friend", Origin: basetypes.AccessGrantOriginDeclaration}}}}}, wantErr: true},
		{name: "invalid grant", node: &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateComplete, AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeProject, Identity: "x", Origin: basetypes.AccessScopeOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: "friend", Origin: "bad"}}}}}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := NormalizeAccessScopes(test.node)
			if (err != nil) != test.wantErr {
				t.Fatalf("NormalizeAccessScopes() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
	parsed := &basetypes.Node{AccessScopeState: basetypes.AccessScopeStateParsed}
	if err := ValidateParsedAccessScopes(nil); err == nil {
		t.Fatal("nil parsed node was accepted")
	}
	if err := ValidateParsedAccessScopes(parsed); err != nil {
		t.Fatalf("parsed empty facts rejected: %v", err)
	}
	parsed.AccessScopeState = basetypes.AccessScopeStateComplete
	if err := ValidateParsedAccessScopes(parsed); err == nil {
		t.Fatal("complete state accepted by parsed validator")
	}
}

func TestAccessScopeValidationFailureModes(t *testing.T) {
	if AccessScopeFingerprint(nil) != "" {
		t.Fatal("nil fingerprint is not empty")
	}
	cases := []*basetypes.Node{
		{AccessScopeState: basetypes.AccessScopeStateUnknown},
		{AccessScopeState: basetypes.AccessScopeStateParsed},
		{AccessScopeState: basetypes.AccessScopeStateIncomplete, AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessScopeOriginDeclaration}}},
		{AccessScopeState: basetypes.AccessScopeStateComplete, AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessScopeOriginDeclaration}, {Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessScopeOriginDeclaration}}},
		{AccessScopeState: basetypes.AccessScopeStateComplete, AccessScopes: []basetypes.AccessScopeFact{{Scope: basetypes.AccessScopeDirectorySubtree, Identity: "project", Origin: basetypes.AccessScopeOriginDeclaration}}},
	}
	for index, node := range cases {
		if err := ValidateIndexedAccessScopes(node); err == nil {
			t.Fatalf("case %d was accepted", index)
		}
	}
}

func TestNormalizeAccessScopeRootRejectsEscapesAndAbsolutePaths(t *testing.T) {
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
		{value: basetypes.AccessRootCurrentPrefix + "src/../internal", err: true},
		{value: basetypes.AccessRootCurrentModule, want: basetypes.AccessRootCurrentModule},
	}
	for _, test := range tests {
		got, err := NormalizeAccessScopeRoot(test.value)
		if (err != nil) != test.err || !test.err && got != test.want {
			t.Fatalf("NormalizeAccessScopeRoot(%q) = %q, %v; want %q, err=%t", test.value, got, err, test.want, test.err)
		}
	}
}
