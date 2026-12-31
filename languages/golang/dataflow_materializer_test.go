package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestGoReturnBindingOrigin preserves slot identity while grading exact assignments.
func TestGoReturnBindingOrigin(t *testing.T) {
	for _, candidate := range []bool{false, true} {
		result := &basetypes.ExtractionResult{}
		em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "flow.go", Language: basetypes.LanguageGo, Result: result})
		callee := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "read", Language: basetypes.LanguageGo, IsResolved: true}
		target := basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: "value", Language: basetypes.LanguageGo, IsResolved: true}
		fact := basetypes.CallFact{Caller: "owner", Callee: callee.InitToNodeID(), CalleeNode: callee, CallLine: 4, CallCol: 8}
		emitGoReturnsTo(fact, basetypes.CallResultFact{Target: target.InitToNodeID(), Position: 1, Meta: map[string]any{basetypes.MetaCandidate: candidate}}, em)
		want := basetypes.OriginASTResolved
		if candidate {
			want = basetypes.OriginASTInferred
		}
		edge := result.Edges[0]
		if edge.Origin != want || edge.From != callee.InitToNodeID() || edge.To != target.InitToNodeID() || edge.Meta[basetypes.MetaReturnPosition] != 1 {
			t.Fatalf("return binding = %+v, want origin %s and exact slot 1", edge, want)
		}
	}
}

// TestGoMaterializesNativeResultFacts keeps declared endpoints and exact binding provenance.
func TestGoMaterializesNativeResultFacts(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "flow.go", Language: basetypes.LanguageGo, Result: result})
	declare := func(kind basetypes.NodeKind, name string) *basetypes.Node {
		node := em.Node(tsemitter.NodeSpec{Kind: kind, Name: name, OwnedByCurrentModule: true})
		node.ID = node.IdentityTarget().NativeNodeID()
		result.AddNode(node)
		return node
	}
	owner := declare(basetypes.KindFunction, "owner")
	callee := declare(basetypes.KindFunction, "read")
	value := declare(basetypes.KindLocal, "value")
	method := basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: "read", Language: em.Language, PkgName: "external"}
	method.ID = method.NativeNodeID()
	em.ToNodeID(method)
	for _, sample := range []struct {
		callee     basetypes.ToNode
		wantSource string
		wantOrigin string
	}{
		{callee.IdentityTarget(), callee.ID, basetypes.OriginASTResolved},
		{method, owner.ID, basetypes.OriginASTInferred},
	} {
		fact := basetypes.CallFact{Caller: owner.ID, Callee: sample.callee.ID, CalleeNode: sample.callee, CallLine: 4, CallCol: 8}
		emitGoReturnsTo(fact, basetypes.CallResultFact{Target: value.ID, Position: 1}, em)
		edge := result.Edges[len(result.Edges)-1]
		if edge.From != sample.wantSource || edge.To != value.ID || edge.Origin != sample.wantOrigin ||
			edge.Meta[basetypes.MetaCalleeTarget] != sample.callee.ID {
			t.Fatalf("binding lost a compact endpoint or exact assignment evidence: %+v", edge)
		}
	}
}

func TestMaterializeGoBaseFacts(t *testing.T) {
	tests := []struct {
		name     string
		facts    *basetypes.FlowFactBuilder
		wantKind basetypes.EdgeKind
		wantFrom string
		wantTo   string
		wantMeta map[string]any
	}{
		{
			name: "assignment fact",
			facts: &basetypes.FlowFactBuilder{Assignments: []basetypes.AssignmentFact{
				{Source: "source", Target: "target", Line: 4},
			}},
			wantKind: basetypes.EdgeValueFlow, wantFrom: "source",
			wantTo: (basetypes.ToNode{Language: basetypes.LanguageGo}).ToNodeID(),
		},
		{
			name: "return fact keeps position",
			facts: &basetypes.FlowFactBuilder{Returns: []basetypes.ReturnFact{
				{Source: "source", Target: "function", Line: 5, Position: 1},
			}},
			wantKind: basetypes.EdgeValueFlow, wantFrom: "source",
			wantTo:   (basetypes.ToNode{Language: basetypes.LanguageGo}).ToNodeID(),
			wantMeta: map[string]any{basetypes.MetaReturnPosition: 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := &basetypes.ExtractionResult{}
			em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "file", Language: basetypes.LanguageGo, Result: result})
			materializeGoBaseFacts(tt.facts, em)
			if len(result.Edges) != 1 {
				t.Fatalf("edge count = %d, want 1", len(result.Edges))
			}
			edge := result.Edges[0]
			if edge.Kind != tt.wantKind || edge.From != tt.wantFrom || edge.To != tt.wantTo {
				t.Fatalf("edge = %#v, want kind=%q from=%q to=%q", edge, tt.wantKind, tt.wantFrom, tt.wantTo)
			}
			for key, value := range tt.wantMeta {
				if edge.Meta[key] != value {
					t.Fatalf("metadata[%q] = %#v, want %#v", key, edge.Meta[key], value)
				}
			}
		})
	}
}

func TestMaterializeGoCallFact(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "file", Language: basetypes.LanguageGo, Result: result})
	callee := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "Sink", Language: basetypes.LanguageGo, IsResolved: false}
	facts := &basetypes.FlowFactBuilder{Calls: []basetypes.CallFact{{
		Callee: callee.ToNodeID(), CalleeNode: callee, CallLine: 8, CallCol: 12, CallClassification: basetypes.UnresolvedTargetClassification(),
		ArgumentFacts: []basetypes.CallArgumentFact{{Source: "input", Position: 1, Meta: map[string]any{
			basetypes.MetaSemanticCategory: "form_value",
		}}},
		ResultFacts: []basetypes.CallResultFact{{Target: "result", Position: 0}},
		Semantic:    basetypes.FlowSemanticFact{Category: "form_value", Helper: "FormValue", QueryKey: "name"},
	}}}

	materializeGoBaseFacts(facts, em)
	if len(result.Edges) != 2 {
		t.Fatalf("edge count = %d, want 2", len(result.Edges))
	}
	arg, ret := result.Edges[0], result.Edges[1]
	if arg.Kind != basetypes.EdgeArgOf || arg.From != "input" || arg.Meta[basetypes.MetaArgIndex] != 1 {
		t.Fatalf("argument edge = %#v", arg)
	}
	if arg.SourceCol != 12 || arg.Meta[basetypes.MetaCalleeTarget] != callee.ToNodeID() {
		t.Fatalf("argument callsite = col %d, metadata %#v", arg.SourceCol, arg.Meta)
	}
	wantResultTo := (basetypes.ToNode{Language: basetypes.LanguageGo}).ToNodeID()
	if ret.Kind != basetypes.EdgeReturnsTo || ret.To != wantResultTo {
		t.Fatalf("return edge = %#v", ret)
	}
	if ret.SourceCol != 12 {
		t.Fatalf("return source column = %d, want 12", ret.SourceCol)
	}
	if ret.Meta[basetypes.MetaSemanticCategory] != "form_value" || ret.Meta[basetypes.MetaQueryKey] != "name" {
		t.Fatalf("return metadata = %#v", ret.Meta)
	}
}

func TestMaterializeGoBaseFactsHandlesNilInputs(t *testing.T) {
	materializeGoBaseFacts(nil, nil)
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "file", Language: basetypes.LanguageGo, Result: result})
	materializeGoBaseFacts(&basetypes.FlowFactBuilder{}, em)
	if len(result.Edges) != 0 {
		t.Fatalf("edge count = %d, want 0", len(result.Edges))
	}
}

// TestMaterializeGoBaseFactsPreservesDirectReturnAndMetadata verifies direct return edges and copied assignment metadata.
func TestMaterializeGoBaseFactsPreservesDirectReturnAndMetadata(t *testing.T) {
	assignmentMeta := map[string]any{"source_kind": "parameter"}
	callee := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "Load", Language: basetypes.LanguageGo, IsResolved: false}
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "file", Language: basetypes.LanguageGo, Result: result})
	facts := &basetypes.FlowFactBuilder{
		Assignments: []basetypes.AssignmentFact{
			{Source: "input", Target: "output", Line: 2, Meta: assignmentMeta},
			{Source: "", Target: "ignored", Line: 3},
		},
		Returns: []basetypes.ReturnFact{
			{Source: callee.ToNodeID(), Target: "value", Line: 4, Position: 1, Kind: basetypes.EdgeReturnsTo},
			{Source: "", Target: "ignored", Line: 5, Position: 1, Kind: basetypes.EdgeReturnsTo},
		},
	}

	materializeGoBaseFacts(facts, em)
	if len(result.Edges) != 2 {
		t.Fatalf("edge count = %d, want 2", len(result.Edges))
	}
	assignmentMeta["source_kind"] = "mutated"
	flow, returned := result.Edges[0], result.Edges[1]
	if flow.Kind != basetypes.EdgeValueFlow || flow.Meta["source_kind"] != "parameter" {
		t.Fatalf("assignment edge = %#v", flow)
	}
	if returned.Kind != basetypes.EdgeReturnsTo || returned.From != callee.ToNodeID() || returned.Meta[basetypes.MetaReturnPosition] != 1 {
		t.Fatalf("return edge = %#v", returned)
	}
}

// TestMaterializeGoCallFactSkipsEmptyFactsAndCopiesSemanticMetadata verifies defensive call-fact handling.
func TestMaterializeGoCallFactSkipsEmptyFactsAndCopiesSemanticMetadata(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "main.go", FileID: "file", Language: basetypes.LanguageGo, Result: result})
	callee := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "Lookup", Language: basetypes.LanguageGo, IsResolved: false}
	fact := basetypes.CallFact{
		Callee: callee.ToNodeID(), CalleeNode: callee, CallLine: 9, CallCol: 4,
		ArgumentFacts: []basetypes.CallArgumentFact{{}, {Source: "input", Position: 1, Meta: map[string]any{"origin": "test"}}},
		ResultFacts:   []basetypes.CallResultFact{{}, {Target: "result", Position: 2}},
		Semantic:      basetypes.FlowSemanticFact{Category: "query", Helper: "Lookup", QueryKey: "id"},
	}

	materializeGoCallFact(fact, em, indexGoMaterializedCalls(em.Result.Edges))
	if len(result.Edges) != 2 {
		t.Fatalf("edge count = %d, want 2", len(result.Edges))
	}
	argument, returned := result.Edges[0], result.Edges[1]
	if argument.Kind != basetypes.EdgeArgOf || argument.Meta["origin"] != "test" || argument.Meta[basetypes.MetaArgIndex] != 1 {
		t.Fatalf("argument edge = %#v", argument)
	}
	if returned.Kind != basetypes.EdgeReturnsTo || returned.Meta[basetypes.MetaSemanticCategory] != "query" || returned.Meta[basetypes.MetaHelper] != "Lookup" || returned.Meta[basetypes.MetaQueryKey] != "id" {
		t.Fatalf("return edge = %#v", returned)
	}
}

// TestGoFactMetadataHelpers verifies semantic metadata and empty metadata copying contracts.
func TestGoFactMetadataHelpers(t *testing.T) {
	meta := cloneGoFactMeta(nil)
	if len(meta) != 0 {
		t.Fatalf("empty metadata = %#v", meta)
	}
	applyGoSemanticMeta(meta, basetypes.FlowSemanticFact{})
	if len(meta) != 0 {
		t.Fatalf("empty semantic fact changed metadata: %#v", meta)
	}
	applyGoSemanticMeta(meta, basetypes.FlowSemanticFact{Category: "header", Helper: "Get"})
	if meta[basetypes.MetaSemanticCategory] != "header" || meta[basetypes.MetaHelper] != "Get" {
		t.Fatalf("semantic metadata = %#v", meta)
	}
	applyGoSemanticMeta(nil, basetypes.FlowSemanticFact{Category: "ignored"})
}
