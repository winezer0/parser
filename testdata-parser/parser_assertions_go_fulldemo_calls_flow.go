package testparser

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// assertGoCallsAndFlow verifies the parse result of calls_and_flow.go.
func assertGoCallsAndFlow(t *testing.T, result *basetypes.ExtractionResult) {
	assertGoCallsAndFlowNodes(t, result)
	assertGoCallsAndFlowEdges(t, result)
}

func assertGoCallsAndFlowNodes(t *testing.T, result *basetypes.ExtractionResult) {
	// Verify types.
	for _, name := range []string{"FieldReadWriteDemo"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("missing type: %s", name)
		}
	}

	// Verify fields (field names do not include the type prefix; ownership is confirmed via receiver meta).
	for _, name := range []string{"Counter", "Label", "Data"} {
		n := findNode(result, basetypes.KindField, name)
		if n == nil {
			t.Errorf("missing field: %s in FieldReadWriteDemo", name)
		} else if n.Meta != nil {
			if r, ok := n.Meta[basetypes.MetaReceiver].(string); ok && r != "FieldReadWriteDemo" {
				t.Errorf("field %s receiver: want FieldReadWriteDemo, got %s", name, r)
			}
		}
	}

	// Verify methods.
	for _, name := range []string{"FieldReadWrite", "ReadFieldsInReturn", "ReadFieldsInArg"} {
		if n := findNode(result, basetypes.KindMethod, name); n == nil {
			t.Errorf("missing method: %s", name)
		}
	}

	// Verify functions.
	for _, name := range []string{"PrintValues", "CompositeLiteralDemo", "CompositeLiteralQualified",
		"ClosureDemo", "GoroutineSpawn", "ChannelDemo", "TypeAssertionDemo",
		"TypeSwitchDemo", "DeferClosure", "VarDeclBlock", "ShortVar"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("missing function: %s", name)
		}
	}

	// Verify closures.
	closures := findNodeKind(result, basetypes.KindClosure)
	if len(closures) == 0 {
		t.Error("calls_and_flow.go: no closure nodes")
	} else {
		hasClosureMeta := false
		for _, c := range closures {
			if c.Meta != nil {
				if v, ok := c.Meta[basetypes.MetaIsClosure].(bool); ok && v {
					hasClosureMeta = true
					break
				}
			}
		}
		if !hasClosureMeta {
			t.Error("no closure node has is_closure=true meta")
		}
	}

	// Verify local variables.
	locals := findNodeKind(result, basetypes.KindLocal)
	if len(locals) == 0 {
		t.Error("calls_and_flow.go: no local variable nodes")
	}
}

func assertGoCallsAndFlowEdges(t *testing.T, result *basetypes.ExtractionResult) {
	// Verify call edges.
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("calls_and_flow.go: no calls edges")
	}

	// Verify reads/writes edges.
	reads := findEdge(result, basetypes.EdgeReads)
	writes := findEdge(result, basetypes.EdgeWrites)
	if len(reads) == 0 {
		t.Error("calls_and_flow.go: no reads edges")
	}
	if len(writes) == 0 {
		t.Error("calls_and_flow.go: no writes edges")
	}

	// Verify spawns edges (goroutine).
	spawns := findEdge(result, basetypes.EdgeSpawns)
	if len(spawns) == 0 {
		t.Error("calls_and_flow.go: no spawns edges (goroutine)")
	}

	// Verify sends/recvs edges (channel).
	sends := findEdge(result, basetypes.EdgeSends)
	recvs := findEdge(result, basetypes.EdgeRecvs)
	if len(sends) == 0 {
		t.Error("calls_and_flow.go: no sends edges (channel)")
	}
	if len(recvs) == 0 {
		t.Error("calls_and_flow.go: no recvs edges (channel)")
	}

	// Verify value_flow edges.
	vf := findEdge(result, basetypes.EdgeValueFlow)
	if len(vf) == 0 {
		t.Error("calls_and_flow.go: no value_flow edges")
	}

	// Verify returns_to edges.
	rt := findEdge(result, basetypes.EdgeReturnsTo)
	if len(rt) == 0 {
		t.Error("calls_and_flow.go: no returns_to edges")
	}
}
