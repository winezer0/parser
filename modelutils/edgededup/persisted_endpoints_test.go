package edgededup

import (
	"testing"

	. "github.com/winezer0/parser/basetypes"
)

func TestNormalizeEdgesDoesNotMaterializeResolvedTargets(t *testing.T) {
	target := ToNode{NodeKind: KindImport, Name: "./dep", FilePath: "dep.go", IsResolved: true}
	result := &ExtractionResult{Edges: []*Edge{{
		From: "NODE::[file]::[main.go]::[main.go]::[1]::[0]",
		To:   target.ToNodeID(), Kind: EdgeImports, SourceFile: "main.go", Line: 1,
	}}}

	Normalize(result)

	if len(result.Nodes) != 0 {
		t.Fatalf("NormalizeEdges materialized %d nodes, want 0", len(result.Nodes))
	}
	if len(result.Edges) != 1 || result.Edges[0].To != target.ToNodeID() {
		t.Fatalf("NormalizeEdges changed the extracted endpoint: %#v", result.Edges)
	}
}

func TestMaterializePersistedEndpointsUsesWhitelist(t *testing.T) {
	arity := ExactArity(2)
	importTarget := ToNode{NodeKind: KindImport, Name: "./dep", FilePath: "dep.go", IsResolved: true}
	methodTarget := ToNode{NodeKind: KindMethod, Method: "Run", TypeName: "Worker", FilePath: "dep.go", Ecosys: "grpc", ArgCount: &arity, IsResolved: true}
	ordinaryTarget := ToNode{NodeKind: KindFunction, Name: "helper", FilePath: "dep.go", IsResolved: true}
	fromID := ToNode{NodeKind: KindFile, Name: "from", FilePath: "main.go", IsResolved: true}.ToNodeID()
	result := &ExtractionResult{Edges: []*Edge{
		{From: fromID, To: importTarget.ToNodeID(), Kind: EdgeImports},
		{From: fromID, To: methodTarget.ToNodeID(), Kind: EdgeEmits},
		{From: fromID, To: ordinaryTarget.ToNodeID(), Kind: EdgeReferences},
	}}

	result.MaterializePersistedEndpoints()

	if len(result.Nodes) != 2 {
		t.Fatalf("materialized node count = %d, want 2", len(result.Nodes))
	}
	if result.Nodes[0].ID != importTarget.ToNodeID() {
		t.Fatalf("materialized node ID = %q, want %q", result.Nodes[0].ID, importTarget.ToNodeID())
	}
	method := result.Nodes[1]
	if method.Ecosys != methodTarget.Ecosys || method.ArgCount == nil || method.ArgCount.String() != arity.String() {
		t.Fatalf("materialized method identity fields lost: %#v", method)
	}
}

func TestMaterializePersistedEndpointsDefersGoExternalCallTarget(t *testing.T) {
	result := &ExtractionResult{Edges: []*Edge{{
		Kind: EdgeCalls,
		To: ToNode{
			NodeKind:    KindFunction,
			Name:        "Command",
			PkgName:     "os/exec",
			Language:    LanguageGo,
			SystemLayer: SystemLayerStdlib,
			IsResolved:  true,
		}.ToNodeID(),
	}}}
	result.MaterializePersistedEndpoints()
	if len(result.Nodes) != 0 {
		t.Fatalf("unclassified Go target was materialized: %#v", result.Nodes)
	}
}

func TestDetachPendingDataflowFactsRemovesOnlyPendingDataflow(t *testing.T) {
	dataflow := &Edge{
		From: "UNRS::[method]::[Exec]::[]::[-1]::[-1]::[Method:Exec]::[Language:go]",
		To:   "UNRS::[function]::[target]::[]::[-1]::[-1]", Kind: EdgeValueFlow,
	}
	call := &Edge{From: ToNode{NodeKind: KindFile, Name: "from", IsResolved: true}.ToNodeID(), To: ToNode{NodeKind: KindFunction, Name: "call", IsResolved: false}.ToNodeID(), Kind: EdgeCalls}
	result := &ExtractionResult{Edges: []*Edge{dataflow, call}}

	DetachPendingDataflowFacts(result)

	if len(result.Edges) != 1 || result.Edges[0] != call {
		t.Fatalf("non-dataflow edges changed: %#v", result.Edges)
	}
	if len(result.PendingDataflowFacts) != 1 || result.PendingDataflowFacts[0].Kind != EdgeValueFlow {
		t.Fatalf("pending facts = %#v, want one value_flow fact", result.PendingDataflowFacts)
	}
}
