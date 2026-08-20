package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestTSClosureNodeBasic(t *testing.T) {
	src := []byte(`function outer() {
    const inner = () => { return 42 };
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.tsx", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var closureNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindClosure {
			closureNode = n
			break
		}
	}
	if closureNode == nil {
		t.Fatal("expected KindClosure node")
	}
	if !strings.HasPrefix(closureNode.ID, "NODE::") && !strings.HasPrefix(closureNode.ID, "UNRS::") {
		t.Fatalf("closure ID should be canonical (NODE:: or UNRS:: prefix), got %s", closureNode.ID)
	}
	if closureNode.Meta == nil || closureNode.Meta[basetypes.MetaIsClosure] != true {
		t.Fatal("expected is_closure meta on closure node")
	}

	var memberOf bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeMemberOf && e.From == closureNode.ID {
			memberOf = true
			break
		}
	}
	if !memberOf {
		t.Fatal("expected EdgeMemberOf for closure")
	}
}

func TestTSClassMethod(t *testing.T) {
	src := []byte(`class Calc {
    add(a: number, b: number): number {
        return a + b;
    }
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.tsx", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindMethod && n.Name == "add" {
			methodNode = n
			break
		}
	}
	if methodNode == nil {
		t.Fatal("expected method node 'add'")
	}
	if methodNode.Meta[basetypes.MetaReceiver] != "Calc" {
		t.Fatalf("expected receiver Calc, got %#v", methodNode.Meta[basetypes.MetaReceiver])
	}
	if methodNode.ArgCount == nil || !methodNode.ArgCount.Contains(2) {
		t.Fatalf("expected arg count 2, got %#v", methodNode.ArgCount)
	}
}

func TestTSInterfaceMethod(t *testing.T) {
	src := []byte(`interface ILogger {
    log(msg: string): void;
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.tsx", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var ifaceNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindInterface && n.Name == "ILogger" {
			ifaceNode = n
			break
		}
	}
	if ifaceNode == nil {
		t.Fatal("expected interface node 'ILogger'")
	}
}

func TestTSVariableNode(t *testing.T) {
	src := []byte(`const MAX = 100;
let name = "hello";
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.tsx", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var constNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindVariable || n.Kind == basetypes.KindConstant {
			constNode = n
			break
		}
	}
	if constNode == nil {
		t.Fatal("expected constant node 'MAX'")
	}
}

func TestTSCallEdge(t *testing.T) {
	src := []byte(`function greet(name: string): string {
    return "Hello " + name;
}
function main() {
    greet("world");
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.tsx", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var callsEdge bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeCalls {
			callsEdge = true
			break
		}
	}
	if !callsEdge {
		t.Error("expected at least 1 EdgeCalls")
	}
}

func TestTSClosureSingleArrowParamIsLocalNotCapture(t *testing.T) {
	src := []byte(`function process(items: string[], suffix: string): string[] {
    return items.map(item => item.trim() + suffix);
}
`)
	extractor := NewTypeScriptExtractor()
	result, err := extractor.Extract("test.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var hasSuffixCapture bool
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCaptures {
			continue
		}
		name, _ := edge.Meta[basetypes.MetaName].(string)
		if name == "item" {
			t.Fatalf("arrow parameter item must not be captured: %#v", edge)
		}
		if name == "suffix" {
			hasSuffixCapture = true
		}
	}
	if !hasSuffixCapture {
		t.Fatal("expected outer suffix to be captured")
	}
}

func TestTSClosureReadsWritesAreOwnedByClosure(t *testing.T) {
	src := []byte(`class Counter {
  value = 0;
  run() {
    const next = () => { this.value += 1; return this.value; };
    return next();
  }
}
`)
	result, err := NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("closure-access.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureID string
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindClosure {
			closureID = node.ID
			break
		}
	}
	if closureID == "" {
		t.Fatal("expected closure node")
	}
	var reads, writes bool
	for _, edge := range result.Edges {
		if edge == nil || edge.From != closureID {
			continue
		}
		reads = reads || edge.Kind == basetypes.EdgeReads
		writes = writes || edge.Kind == basetypes.EdgeWrites
	}
	if !reads || !writes {
		t.Fatalf("closure access edges reads=%v writes=%v; edges=%#v", reads, writes, result.Edges)
	}
}
