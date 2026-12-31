package edgevalidation

import (
	"testing"

	. "github.com/winezer0/parser/basetypes"
)

func TestValidateEdgeSemanticContract(t *testing.T) {
	tests := []struct {
		name  string
		edge  *Edge
		valid bool
	}{
		{
			name:  "implements type to interface",
			edge:  &Edge{From: ToNode{NodeKind: KindType, Name: "Impl", IsResolved: true}.ToNodeID(), To: ToNode{NodeKind: KindInterface, Name: "Runner", IsResolved: false}.ToNodeID(), Kind: EdgeImplements},
			valid: true,
		},
		{
			name: "rejects reversed implements",
			edge: &Edge{From: ToNode{NodeKind: KindInterface, Name: "Runner", IsResolved: true}.ToNodeID(), To: ToNode{NodeKind: KindType, Name: "Impl", IsResolved: false}.ToNodeID(), Kind: EdgeImplements},
		},
		{
			name:  "reads function to field",
			edge:  &Edge{From: ToNode{NodeKind: KindFunction, Name: "read", IsResolved: true}.ToNodeID(), To: ToNode{NodeKind: KindField, Name: "host", IsResolved: true}.ToNodeID(), Kind: EdgeReads},
			valid: true,
		},
		{
			name:  "references file to type",
			edge:  &Edge{From: ToNode{NodeKind: KindFile, Name: "main.go", IsResolved: true}.ToNodeID(), To: ToNode{NodeKind: KindType, Name: "Config", IsResolved: true}.ToNodeID(), Kind: EdgeReferences},
			valid: true,
		},
		{
			name:  "DI provides file to implementation type",
			edge:  &Edge{From: ToNode{NodeKind: KindFile, Name: "services.yaml", IsResolved: true}.ToNodeID(), To: ToNode{NodeKind: KindType, Name: "ServiceImpl", IsResolved: false}.ToNodeID(), Kind: EdgeProvides},
			valid: true,
		},
		{
			name:  "annotates type",
			edge:  &Edge{From: ToNode{NodeKind: KindType, Name: "Controller", IsResolved: true}.ToNodeID(), To: ToNode{NodeKind: KindType, Name: "RestController", IsResolved: true}.ToNodeID(), Kind: EdgeAnnotated},
			valid: true,
		},
		{
			name:  "queries function to table",
			edge:  &Edge{From: ToNode{NodeKind: KindFunction, Name: "listUsers", IsResolved: true}.ToNodeID(), To: ToNode{NodeKind: KindTable, Name: "users", IsResolved: true}.ToNodeID(), Kind: EdgeQueries},
			valid: true,
		},
		{
			name:  "parameter belongs to closure",
			edge:  &Edge{From: ToNode{NodeKind: KindParam, Name: "value", IsResolved: true}.ToNodeID(), To: ToNode{NodeKind: KindClosure, Name: "callback", IsResolved: true}.ToNodeID(), Kind: EdgeParamOf},
			valid: true,
		},
		{
			name: "rejects parameter member ownership",
			edge: &Edge{From: ToNode{NodeKind: KindParam, Name: "value", IsResolved: true}.ToNodeID(), To: ToNode{NodeKind: KindFunction, Name: "run", IsResolved: true}.ToNodeID(), Kind: EdgeMemberOf},
		},
		{
			name: "rejects type as query source",
			edge: &Edge{From: ToNode{NodeKind: KindType, Name: "User", IsResolved: true}.ToNodeID(), To: ToNode{NodeKind: KindTable, Name: "users", IsResolved: true}.ToNodeID(), Kind: EdgeQueries},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := Validate(nil, tc.edge)
			if tc.valid && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
			if !tc.valid && err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

// TestValidateNativeEndpoints preserves semantic direction checks for opaque node IDs.
func TestValidateNativeEndpoints(t *testing.T) {
	owner := &Node{Kind: KindFunction, Name: "load", FilePath: "sample.go", StartLine: 2}
	owner.ID = owner.IdentityTarget().NativeNodeID()
	target := ToNode{NodeKind: KindType, Name: "Config", Language: LanguageGo}
	target.ID = target.NativeNodeID()
	edge := &Edge{Kind: EdgeReturns, From: owner.ID}
	edge.SetTarget(target)
	result := &ExtractionResult{Nodes: []*Node{owner}, Edges: []*Edge{edge}}
	if err := ValidateAll(result); err != nil {
		t.Fatalf("native return edge rejected: %v", err)
	}
	edge.SetSourceID(ToNode{NodeKind: KindFunction, Name: "unknown", IsResolved: true}.NativeNodeID())
	if err := ValidateAll(result); err == nil {
		t.Fatal("native return edge accepted without a source declaration")
	}
	edge.SetSourceID(owner.ID)
	target.NodeKind = KindField
	target.ID = target.NativeNodeID()
	edge.SetTarget(target)
	if err := ValidateAll(result); err == nil {
		t.Fatal("native return edge accepted with a field target")
	}
}

func TestValidateParameterOwnership(t *testing.T) {
	param := ToNode{NodeKind: KindParam, Name: "value", IsResolved: true}.ToNodeID()
	first := ToNode{NodeKind: KindFunction, Name: "first", IsResolved: true}.ToNodeID()
	second := ToNode{NodeKind: KindFunction, Name: "second", IsResolved: true}.ToNodeID()
	nodes := []*Node{{ID: param, Kind: KindParam, Name: "value"}}
	if err := ValidateParameterOwnership(nodes, []*Edge{{From: param, To: first, Kind: EdgeParamOf}}); err != nil {
		t.Fatalf("valid ownership rejected: %v", err)
	}
	for _, edges := range [][]*Edge{
		nil,
		{{From: param, To: first, Kind: EdgeParamOf}, {From: param, To: second, Kind: EdgeParamOf}},
		{{From: param, To: first, Kind: EdgeMemberOf}},
	} {
		if err := ValidateParameterOwnership(nodes, edges); err == nil {
			t.Fatalf("invalid ownership accepted: %#v", edges)
		}
	}
}

func TestEdgeSemanticContractsAreNonEmpty(t *testing.T) {
	for _, kind := range KnownEdgeSemanticContractKinds() {
		contract, ok := EdgeSemanticContractFor(kind)
		if !ok {
			t.Errorf("%s has no endpoint contract", kind)
			continue
		}
		if len(contract.From) == 0 || len(contract.To) == 0 {
			t.Errorf("%s has an empty endpoint contract", kind)
		}
	}
}

func TestUncontractedEdgeKinds(t *testing.T) {
	edges := []*Edge{
		{Kind: EdgeCalls},
		{Kind: EdgeKind("future_edge")},
		{Kind: EdgeKind("future_edge")},
		nil,
	}
	got := UncontractedKinds(edges)
	if len(got) != 1 || got[0] != EdgeKind("future_edge") {
		t.Fatalf("unexpected uncontracted edge kinds: %v", got)
	}
}
