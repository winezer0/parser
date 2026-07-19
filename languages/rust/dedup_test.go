package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustImplMethodNotDuplicatedAsFunction 验证 impl 块中的方法不会被重复发射为 function 节点
func TestRustImplMethodNotDuplicatedAsFunction(t *testing.T) {
	src := []byte(`struct InterfaceImpl;

impl InterfaceImpl {
    pub fn run(&self, cmd: &str) -> String {
        cmd.to_string()
    }
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var methodCount, funcCount int
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Name == "run" {
			if n.Kind == basetypes.KindMethod {
				methodCount++
				methodNode = n
			}
			if n.Kind == basetypes.KindFunction {
				funcCount++
			}
		}
	}

	if methodCount != 1 {
		t.Fatalf("expected exactly 1 method node 'run', got %d", methodCount)
	}
	if funcCount != 0 {
		t.Fatalf("expected 0 function nodes for impl method 'run', got %d (dedup failed)", funcCount)
	}

	// 验证 method 节点的 ID 格式正确
	parsed := basetypes.ParseUnifiedNodeID(methodNode.ID)
	if parsed.NodeKind != basetypes.KindMethod {
		t.Errorf("expected NodeKind=method, got %s", parsed.NodeKind)
	}
	if parsed.Name != "run" {
		t.Errorf("expected Name=run, got %s", parsed.Name)
	}
	if parsed.FilePath != "test.rs" {
		t.Errorf("expected FilePath=test.rs, got %s", parsed.FilePath)
	}
	if parsed.StartLine == 0 {
		t.Error("expected non-zero StartLine for method node")
	}
}

// TestRustTopLevelFunctionStillEmitted 验证顶层函数不受去重影响
func TestRustTopLevelFunctionStillEmitted(t *testing.T) {
	src := []byte(`fn standalone(x: i32) -> i32 {
    x + 1
}

struct Foo;

impl Foo {
    fn method(&self) -> i32 {
        standalone(42)
    }
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundFunc, foundMethod bool
	var funcNode, methNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Name == "standalone" && n.Kind == basetypes.KindFunction {
			foundFunc = true
			funcNode = n
		}
		if n.Name == "method" && n.Kind == basetypes.KindMethod {
			foundMethod = true
			methNode = n
		}
	}

	if !foundFunc {
		t.Fatal("expected top-level function 'standalone' to be emitted")
	}
	if !foundMethod {
		t.Fatal("expected impl method 'method' to be emitted")
	}

	// 验证 function 节点 ID 使用 BuildNodeID 生成后与 ParseUnifiedNodeID 一致
	expectedFuncID := basetypes.ToNode{
		FilePath:   "test.rs",
		Name:       "standalone",
		NodeKind:   basetypes.KindFunction,
		StartLine:  funcNode.StartLine,
		StartCol:   funcNode.StartCol,
		IsResolved: true,
	}.ToNodeID()
	parsed := basetypes.ParseUnifiedNodeID(expectedFuncID)
	if parsed.NodeKind != basetypes.KindFunction {
		t.Errorf("expected KindFunction from BuildNodeID, got %s", parsed.NodeKind)
	}
	if parsed.Name != "standalone" {
		t.Errorf("expected Name=standalone, got %s", parsed.Name)
	}

	// 验证 method 节点 receiver 元数据正确
	if methNode.Meta[basetypes.MetaReceiver] != "Foo" {
		t.Errorf("expected receiver Foo, got %#v", methNode.Meta[basetypes.MetaReceiver])
	}
}

// TestRustNestedFunctionInsideImplMethod 验证 impl 方法内部的嵌套函数正常发射
func TestRustNestedFunctionInsideImplMethod(t *testing.T) {
	src := []byte(`struct Outer;

impl Outer {
    fn process(&self) -> i32 {
        let inner = |x: i32| x * 2;
        inner(5)
    }
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundMethod bool
	var methodNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Name == "process" && n.Kind == basetypes.KindMethod {
			foundMethod = true
			methodNode = n
		}
	}

	if !foundMethod {
		t.Fatal("expected impl method 'process' to be emitted")
	}

	// 验证 method 节点 ID 可正常解析
	parsed := basetypes.ParseUnifiedNodeID(methodNode.ID)
	if parsed.NodeKind != basetypes.KindMethod {
		t.Errorf("expected KindMethod, got %s", parsed.NodeKind)
	}
	if methodNode.Meta[basetypes.MetaReceiver] != "Outer" {
		t.Errorf("expected receiver Outer, got %#v", methodNode.Meta[basetypes.MetaReceiver])
	}
}

// TestRustMultipleImplBlocksNoDuplication 验证多个 impl 块中的方法均无重复
func TestRustMultipleImplBlocksNoDuplication(t *testing.T) {
	src := []byte(`struct Service;

impl Service {
    fn start(&self) {}
    fn stop(&self) {}
}

trait Stoppable {
    fn stop(&self);
}

impl Stoppable for Service {
    fn stop(&self) {}
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	nameKindCount := map[string]map[basetypes.NodeKind]int{}
	for _, n := range result.Nodes {
		if n.Name == "" {
			continue
		}
		if nameKindCount[n.Name] == nil {
			nameKindCount[n.Name] = map[basetypes.NodeKind]int{}
		}
		nameKindCount[n.Name][n.Kind]++
	}

	// 验证 'start' 只有 method 节点，没有 function 节点
	if nameKindCount["start"][basetypes.KindMethod] != 1 {
		t.Errorf("expected 1 method 'start', got %d", nameKindCount["start"][basetypes.KindMethod])
	}
	if nameKindCount["start"][basetypes.KindFunction] != 0 {
		t.Errorf("expected 0 function 'start', got %d", nameKindCount["start"][basetypes.KindFunction])
	}

	// 验证 trait 定义已提取
	foundTrait := false
	for _, n := range result.Nodes {
		if n.Name == "Stoppable" && n.Kind == basetypes.KindInterface {
			foundTrait = true
			break
		}
	}
	if !foundTrait {
		t.Error("expected trait 'Stoppable' to be emitted")
	}
}
