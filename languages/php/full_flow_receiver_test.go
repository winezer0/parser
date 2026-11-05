package php

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// phpCallReceiverTarget expresses the expected unresolved receiver boundary in flow assertions.
func phpCallReceiverTarget(receiverType string) string {
	if receiverType != "" {
		return receiverType
	}
	return "*"
}

func TestPHPMemberValueFlowTargetFollowsReceiverJoin(t *testing.T) {
	const source = `<?php
class A { function ping($x) { return $x; } }
class B { function ping($x) { return $x; } }
function run($flag) {
 $p = new A();
 if ($flag) { $p = new B(); $p->ping(1); }
 else { $p->ping(2); }
 $p->ping(3);
 $q = $p->ping(4);
}
`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"base", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
		{"full_only", fullOnly},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("member_flow.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			want := map[int]string{6: "b", 7: "a", 8: "", 9: ""}
			calls := map[int]string{}
			callCols := map[int]int{}
			arguments := map[int]int{}
			returns := 0
			for _, edge := range result.Edges {
				if edge == nil || edge.Kind != basetypes.EdgeCalls {
					continue
				}
				_, ok := want[edge.Line]
				if !ok {
					continue
				}
				target := basetypes.ToNodeFromID(edge.To)
				if target.Method == "ping" || target.Name == "ping" {
					calls[edge.Line] = edge.To
					callCols[edge.Line] = edge.SourceCol
				}
			}
			for _, edge := range result.Edges {
				if edge == nil {
					continue
				}
				receiver, ok := want[edge.Line]
				if !ok {
					continue
				}
				switch edge.Kind {
				case basetypes.EdgeArgOf:
					target := basetypes.ToNodeFromID(edge.To)
					if target.Method != "ping" && target.Name != "ping" {
						continue
					}
					arguments[edge.Line]++
					if target.NodeKind != basetypes.KindMethod || target.TypeName != phpCallReceiverTarget(receiver) || edge.Meta[basetypes.MetaArgIndex] != 1 || edge.SourceCol != callCols[edge.Line] {
						t.Errorf("line %d arg_of=%#v, want %s.ping slot 1", edge.Line, edge, phpCallReceiverTarget(receiver))
					}
				case basetypes.EdgeReturnsTo:
					if edge.Line == 9 {
						if phpConservativeResult(t, edge) {
							continue
						}
						returns++
						if edge.From != calls[9] || edge.SourceCol != callCols[9] {
							t.Errorf("return source %q, want call target %q", edge.From, calls[9])
						}
					}
				}
			}
			for line := range want {
				if calls[line] == "" || arguments[line] != 1 {
					t.Errorf("line %d call=%q arg_of count=%d, want one of each", line, calls[line], arguments[line])
				}
			}
			if returns == 0 {
				t.Error("missing returns_to at member assignment")
			}
		})
	}
}

// phpConservativeResult validates an additional obligation without replacing the original call endpoint assertion.
func phpConservativeResult(t *testing.T, edge *basetypes.Edge) bool {
	t.Helper()
	if edge.Meta[basetypes.MetaValueAssumption] != basetypes.ValueAssumptionOpaqueCall {
		return false
	}
	fact := basetypes.DataflowFactFromEdge(edge)
	if edge.Meta[basetypes.MetaValueProof] != basetypes.ValueProofCandidate || edge.Meta[basetypes.MetaCandidate] != true || edge.From != fact.CallerCallable || !fact.ReturnsToCall || !fact.HasReturnIndex {
		t.Errorf("invalid conservative result obligation: %+v", edge)
	}
	return true
}

func TestPHPDynamicMemberArgumentRemainsUnresolved(t *testing.T) {
	const source = `<?php
class A { function sink($x) {} }
function dyn($name) { $p = new A(); $p->$name(1); }
`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"base", pipeline.DefaultExtractOptions()},
		{"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewPHPExtractorWithOptions(mode.options).Extract("dynamic_flow.php", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var call, argument *basetypes.Edge
			for _, edge := range result.Edges {
				if edge == nil || edge.Line != 3 {
					continue
				}
				if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaDynamicMechanism] == string(basetypes.DynamicMechanismDynamicProperty) {
					call = edge
				}
				if edge.Kind == basetypes.EdgeArgOf && basetypes.ToNodeFromID(edge.To).Method == "name" {
					argument = edge
				}
			}
			if call == nil || argument == nil {
				t.Fatalf("missing dynamic call/arg: call=%#v arg=%#v", call, argument)
			}
			if call.To != argument.To || call.SourceCol != argument.SourceCol || basetypes.ToNodeFromID(argument.To).TypeName != "*" || !basetypes.IsUnresolvedTarget(argument.To) {
				t.Errorf("dynamic argument gained a confirmed receiver: call=%#v arg=%#v", call, argument)
			}
		})
	}
}
