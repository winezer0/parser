package testparser

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// assertGoCallsAndFlow 验证 calls_and_flow.go 的解析结果
func assertGoCallsAndFlow(t *testing.T, result *basetypes.ExtractionResult) {
	assertGoCallsAndFlowNodes(t, result)
	assertGoCallsAndFlowEdges(t, result)
}

func assertGoCallsAndFlowNodes(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证类型
	for _, name := range []string{"FieldReadWriteDemo"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("missing type: %s", name)
		}
	}

	// 验证字段（字段名不包含类型前缀，通过 receiver meta 确认归属）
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

	// 验证方法
	for _, name := range []string{"FieldReadWrite", "ReadFieldsInReturn", "ReadFieldsInArg"} {
		if n := findNode(result, basetypes.KindMethod, name); n == nil {
			t.Errorf("missing method: %s", name)
		}
	}

	// 验证函数
	for _, name := range []string{"PrintValues", "CompositeLiteralDemo", "CompositeLiteralQualified",
		"ClosureDemo", "GoroutineSpawn", "ChannelDemo", "TypeAssertionDemo",
		"TypeSwitchDemo", "DeferClosure", "VarDeclBlock", "ShortVar"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("missing function: %s", name)
		}
	}

	// 验证闭包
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

	// 验证局部变量
	locals := findNodeKind(result, basetypes.KindLocal)
	if len(locals) == 0 {
		t.Error("calls_and_flow.go: no local variable nodes")
	}
}

func assertGoCallsAndFlowEdges(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证调用边
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("calls_and_flow.go: no calls edges")
	}

	// 验证 reads/writes 边
	reads := findEdge(result, basetypes.EdgeReads)
	writes := findEdge(result, basetypes.EdgeWrites)
	if len(reads) == 0 {
		t.Error("calls_and_flow.go: no reads edges")
	}
	if len(writes) == 0 {
		t.Error("calls_and_flow.go: no writes edges")
	}

	// 验证 spawns 边（goroutine）
	spawns := findEdge(result, basetypes.EdgeSpawns)
	if len(spawns) == 0 {
		t.Error("calls_and_flow.go: no spawns edges (goroutine)")
	}

	// 验证 sends/recvs 边（channel）
	sends := findEdge(result, basetypes.EdgeSends)
	recvs := findEdge(result, basetypes.EdgeRecvs)
	if len(sends) == 0 {
		t.Error("calls_and_flow.go: no sends edges (channel)")
	}
	if len(recvs) == 0 {
		t.Error("calls_and_flow.go: no recvs edges (channel)")
	}

	// 验证 value_flow 边
	vf := findEdge(result, basetypes.EdgeValueFlow)
	if len(vf) == 0 {
		t.Error("calls_and_flow.go: no value_flow edges")
	}

	// 验证 returns_to 边
	rt := findEdge(result, basetypes.EdgeReturnsTo)
	if len(rt) == 0 {
		t.Error("calls_and_flow.go: no returns_to edges")
	}
}
