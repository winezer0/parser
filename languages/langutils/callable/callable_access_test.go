package callable

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestAccessBoundariesPreserveIndependentFacts verifies append, deduplication, and defensive reads.
func TestAccessBoundariesPreserveIndependentFacts(t *testing.T) {
	node := &basetypes.Node{}
	declaration := basetypes.AccessBoundaryFact{Scope: basetypes.AccessScopePackage, Origin: basetypes.AccessBoundaryOriginDeclaration}
	container := basetypes.AccessBoundaryFact{Scope: basetypes.AccessScopeDirectorySubtree, Root: "src", Origin: basetypes.AccessBoundaryOriginContainer}
	AppendAccessBoundary(node, declaration)
	AppendAccessBoundary(node, declaration)
	declaration.Grants = []basetypes.AccessGrant{{Identity: "tests", Origin: basetypes.AccessGrantOriginDeclaration}, {Identity: "tests", Origin: basetypes.AccessGrantOriginDeclaration}, {Identity: " "}}
	AppendAccessBoundary(node, declaration)
	declaration.Grants = []basetypes.AccessGrant{{Identity: "tools", Origin: basetypes.AccessGrantOriginConfiguration}}
	AppendAccessBoundary(node, declaration)
	AppendAccessBoundary(node, container)
	boundaries := AccessBoundaries(node)
	if len(boundaries) != 2 || boundaries[0].Scope != declaration.Scope || len(boundaries[0].Grants) != 2 || boundaries[0].Grants[0].Identity != "tests" || boundaries[0].Grants[0].Origin != basetypes.AccessGrantOriginDeclaration || boundaries[0].Grants[1].Identity != "tools" || boundaries[1].Root != container.Root {
		t.Fatalf("boundaries = %#v", boundaries)
	}
	boundaries[0].Scope = basetypes.AccessScopeFile
	if AccessBoundaries(node)[0].Scope != basetypes.AccessScopePackage {
		t.Fatal("AccessBoundaries returned shared storage")
	}
}

// TestAccessBoundariesStructuredFacts verifies structured grants are defensive copies.
func TestAccessBoundariesDecodeSerializedFacts(t *testing.T) {
	node := &basetypes.Node{AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeAssembly, Identity: "service", Origin: basetypes.AccessBoundaryOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: "tests", Origin: basetypes.AccessGrantOriginDeclaration}, {Identity: "tools", Origin: basetypes.AccessGrantOriginConfiguration}}}}}
	boundaries := AccessBoundaries(node)
	if len(boundaries) != 1 || boundaries[0].Scope != basetypes.AccessScopeAssembly || boundaries[0].Identity != "service" || len(boundaries[0].Grants) != 2 || boundaries[0].Grants[1].Identity != "tools" {
		t.Fatalf("boundaries = %#v", boundaries)
	}
	boundaries[0].Grants[0].Identity = "mutated"
	if AccessBoundaries(node)[0].Grants[0].Identity != "tests" {
		t.Fatal("serialized friend identities shared storage")
	}
}

// TestAccessBoundaryNilOperations verifies optional boundary metadata is safe.
func TestAccessBoundaryNilOperations(t *testing.T) {
	MarkParsedAccessBoundaries(nil)
	SetAccessBoundaries(nil, nil)
	AppendAccessBoundary(nil, basetypes.AccessBoundaryFact{Scope: basetypes.AccessScopeFile})
	if AccessBoundaries(nil) != nil {
		t.Fatal("nil node returned boundaries")
	}
	node := &basetypes.Node{AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeFile}}}
	SetAccessBoundaries(node, nil)
	if len(node.AccessBoundaries) != 0 {
		t.Fatal("empty boundaries were not removed")
	}
}

func TestAccessBoundaryStateAndFingerprint(t *testing.T) {
	node := &basetypes.Node{AccessBoundaryState: basetypes.AccessBoundaryStateComplete, AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessBoundaryOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: "friend", Origin: basetypes.AccessGrantOriginConfiguration}}}}}
	first := AccessBoundaryFingerprint(node)
	ordered := &basetypes.Node{AccessBoundaryState: basetypes.AccessBoundaryStateComplete, AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessBoundaryOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: "friend", Origin: basetypes.AccessGrantOriginConfiguration}}}}}
	if first != AccessBoundaryFingerprint(ordered) {
		t.Fatal("equivalent boundary facts produced different fingerprints")
	}
	node.AccessBoundaries[0].Grants = []basetypes.AccessGrant{{Identity: "friend", Origin: basetypes.AccessGrantOriginDeclaration}}
	if first == AccessBoundaryFingerprint(node) {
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
	if decoded.AccessBoundaryState != basetypes.AccessBoundaryStateUnknown {
		t.Fatalf("missing state = %q, want unknown", decoded.AccessBoundaryState)
	}
}

func TestValidateIndexedAccessBoundariesRejectsIncompleteCompleteFacts(t *testing.T) {
	node := &basetypes.Node{AccessBoundaryState: basetypes.AccessBoundaryStateComplete, AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeAssembly, Origin: basetypes.AccessBoundaryOriginDeclaration}}}
	if err := ValidateIndexedAccessBoundaries(node); err == nil || !errors.Is(err, ErrAccessBoundaryIdentityIncomplete) {
		t.Fatal("complete boundary with missing identity was accepted")
	}
	node.AccessBoundaryState = basetypes.AccessBoundaryStateIncomplete
	if err := ValidateIndexedAccessBoundaries(node); err != nil {
		t.Fatalf("incomplete boundary rejected: %v", err)
	}
}

func TestAccessBoundaryErrorsAreClassifiable(t *testing.T) {
	if err := NormalizeAccessBoundaries(nil); !errors.Is(err, ErrAccessBoundaryInvalid) {
		t.Fatalf("nil normalization error = %v", err)
	}
	invalidState := &basetypes.Node{AccessBoundaryState: basetypes.AccessBoundaryStateComplete}
	if err := ValidateParsedAccessBoundaries(invalidState); !errors.Is(err, ErrAccessBoundaryStateInvalid) {
		t.Fatalf("parsed state error = %v", err)
	}
	marker := &basetypes.Node{AccessBoundaryState: basetypes.AccessBoundaryStateIncomplete, AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeDirectorySubtree, Root: basetypes.AccessRootCurrentModule, Identity: "project", Origin: basetypes.AccessBoundaryOriginDeclaration}}}
	if err := ValidateIndexedAccessBoundaries(marker); !errors.Is(err, ErrAccessBoundaryMarker) {
		t.Fatalf("marker error = %v", err)
	}
	invalidShape := &basetypes.Node{AccessBoundaryState: basetypes.AccessBoundaryStateComplete, AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeInvalid, Identity: "project", Origin: basetypes.AccessBoundaryOriginDeclaration}}}
	if err := ValidateIndexedAccessBoundaries(invalidShape); !errors.Is(err, ErrAccessBoundaryInvalid) {
		t.Fatalf("invalid shape error = %v", err)
	}
	if _, err := NormalizeAccessBoundaryRoot("../src"); !errors.Is(err, ErrAccessBoundaryInvalid) {
		t.Fatalf("invalid root error = %v", err)
	}
}

func TestNormalizeAndValidateAccessBoundaries(t *testing.T) {
	tests := []struct {
		name    string
		node    *basetypes.Node
		wantErr bool
	}{
		{name: "nil", node: nil, wantErr: true},
		{name: "sort grants", node: &basetypes.Node{AccessBoundaryState: basetypes.AccessBoundaryStateComplete, AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessBoundaryOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: "z", Origin: basetypes.AccessGrantOriginConfiguration}, {Identity: "a", Origin: basetypes.AccessGrantOriginDeclaration}, {Identity: "a", Origin: basetypes.AccessGrantOriginDeclaration}}}}}, wantErr: false},
		{name: "blank grant", node: &basetypes.Node{AccessBoundaryState: basetypes.AccessBoundaryStateComplete, AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessBoundaryOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: " ", Origin: basetypes.AccessGrantOriginDeclaration}}}}}, wantErr: true},
		{name: "invalid scope", node: &basetypes.Node{AccessBoundaryState: basetypes.AccessBoundaryStateComplete, AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeInvalid, Identity: "x", Origin: basetypes.AccessBoundaryOriginDeclaration}}}, wantErr: true},
		{name: "invalid origin", node: &basetypes.Node{AccessBoundaryState: basetypes.AccessBoundaryStateComplete, AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeProject, Identity: "x", Origin: "bad"}}}, wantErr: true},
		{name: "file grant", node: &basetypes.Node{AccessBoundaryState: basetypes.AccessBoundaryStateComplete, AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeFile, Identity: "x", Origin: basetypes.AccessBoundaryOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: "friend", Origin: basetypes.AccessGrantOriginDeclaration}}}}}, wantErr: true},
		{name: "invalid grant", node: &basetypes.Node{AccessBoundaryState: basetypes.AccessBoundaryStateComplete, AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeProject, Identity: "x", Origin: basetypes.AccessBoundaryOriginDeclaration, Grants: []basetypes.AccessGrant{{Identity: "friend", Origin: "bad"}}}}}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := NormalizeAccessBoundaries(test.node)
			if (err != nil) != test.wantErr {
				t.Fatalf("NormalizeAccessBoundaries() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
	parsed := &basetypes.Node{AccessBoundaryState: basetypes.AccessBoundaryStateParsed}
	if err := ValidateParsedAccessBoundaries(nil); err == nil {
		t.Fatal("nil parsed node was accepted")
	}
	if err := ValidateParsedAccessBoundaries(parsed); err != nil {
		t.Fatalf("parsed empty facts rejected: %v", err)
	}
	parsed.AccessBoundaryState = basetypes.AccessBoundaryStateComplete
	if err := ValidateParsedAccessBoundaries(parsed); err == nil {
		t.Fatal("complete state accepted by parsed validator")
	}
}

func TestAccessBoundaryValidationFailureModes(t *testing.T) {
	if AccessBoundaryFingerprint(nil) != "" {
		t.Fatal("nil fingerprint is not empty")
	}
	cases := []*basetypes.Node{
		{AccessBoundaryState: basetypes.AccessBoundaryStateUnknown},
		{AccessBoundaryState: basetypes.AccessBoundaryStateParsed},
		{AccessBoundaryState: basetypes.AccessBoundaryStateIncomplete, AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessBoundaryOriginDeclaration}}},
		{AccessBoundaryState: basetypes.AccessBoundaryStateComplete, AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessBoundaryOriginDeclaration}, {Scope: basetypes.AccessScopeProject, Identity: "project", Origin: basetypes.AccessBoundaryOriginDeclaration}}},
		{AccessBoundaryState: basetypes.AccessBoundaryStateComplete, AccessBoundaries: []basetypes.AccessBoundaryFact{{Scope: basetypes.AccessScopeDirectorySubtree, Identity: "project", Origin: basetypes.AccessBoundaryOriginDeclaration}}},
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
		{value: basetypes.AccessRootCurrentPrefix + "src/../internal", err: true},
		{value: basetypes.AccessRootCurrentModule, want: basetypes.AccessRootCurrentModule},
	}
	for _, test := range tests {
		got, err := NormalizeAccessBoundaryRoot(test.value)
		if (err != nil) != test.err || !test.err && got != test.want {
			t.Fatalf("NormalizeAccessBoundaryRoot(%q) = %q, %v; want %q, err=%t", test.value, got, err, test.want, test.err)
		}
	}
}
