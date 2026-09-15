package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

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
		ArgumentFacts: []basetypes.CallArgumentFact{{Source: "input", Position: 0, Meta: map[string]any{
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
	if arg.Kind != basetypes.EdgeArgOf || arg.From != "input" || arg.Meta[basetypes.MetaArgIndex] != 0 {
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
