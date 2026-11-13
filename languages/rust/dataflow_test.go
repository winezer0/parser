package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestRsDataflow_LetDeclValueFlow(t *testing.T) {
	src := []byte(`fn run() {
    let x = 42;
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var localNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal && n.Name == "x" {
			localNode = n
			break
		}
	}
	if localNode == nil {
		t.Fatal("expected local node 'x' not found")
	}
	var valueFlow bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeValueFlow && e.To == localNode.ID {
			valueFlow = true
			break
		}
	}
	if !valueFlow {
		t.Fatal("expected EdgeValueFlow from literal to local x")
	}
}

// TestRsDataflow_AssignmentVersions separates sequential writes at their source tokens.
func TestRsDataflow_AssignmentVersions(t *testing.T) {
	src := []byte(`fn run() {
    let mut x = 1;
    x = 42;
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	locals := map[string]int{}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal && n.Name == "x" {
			locals[n.ID] = n.StartLine
		}
	}
	values := map[int][]string{}
	for _, e := range result.Edges {
		if line, ok := locals[e.To]; ok && e.Kind == basetypes.EdgeValueFlow {
			values[line] = append(values[line], basetypes.ToNodeFromID(e.From).Name)
		}
	}
	if len(locals) != 2 || len(values[2]) != 1 || values[2][0] != "1" || len(values[3]) != 1 || values[3][0] != "42" {
		t.Fatalf("unexpected sequential assignment values: %#v", values)
	}
}

func TestRsDataflow_CallArgEdge(t *testing.T) {
	src := []byte(`fn add(a: i32, b: i32) -> i32 {
    a + b
}
fn run() {
    let result = add(10, 20);
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var argEdge0, argEdge1 bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeArgOf {
			idx, _ := e.Meta[basetypes.MetaArgIndex].(int)
			if idx == 1 {
				argEdge0 = true
			}
			if idx == 2 {
				argEdge1 = true
			}
		}
	}
	if !argEdge0 {
		t.Fatal("expected EdgeArgOf with arg_index=1 for literal 10")
	}
	if !argEdge1 {
		t.Fatal("expected EdgeArgOf with arg_index=2 for literal 20")
	}
}

func TestRsDataflow_ReturnStatementProducesValueFlow(t *testing.T) {
	src := []byte(`fn identity(v: i32) -> i32 {
    return v;
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var returnsTo bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeValueFlow {
			returnsTo = true
			break
		}
	}
	if !returnsTo {
		t.Fatal("expected EdgeValueFlow from return value to identity")
	}
}

func TestRsDataflow_FlowFromParamToLocal(t *testing.T) {
	src := []byte(`fn run(input: i32) {
    let x = input;
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var localNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal && n.Name == "x" {
			localNode = n
			break
		}
	}
	if localNode == nil {
		t.Fatal("expected local node 'x' not found")
	}
	var fromParam bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeValueFlow && e.To == localNode.ID {
			for _, n := range result.Nodes {
				if n.ID == e.From && n.Kind == basetypes.KindParam {
					fromParam = true
				}
			}
		}
	}
	if !fromParam {
		t.Fatal("expected EdgeValueFlow from param 'input' to local x")
	}
}

func TestRsDataflow_CallReturnsToLocal(t *testing.T) {
	src := []byte(`fn greet() -> &'static str {
    "hello"
}
fn run() {
    let msg = greet();
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var localNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal && n.Name == "msg" {
			localNode = n
			break
		}
	}
	if localNode == nil {
		t.Fatal("expected local node 'msg' not found")
	}
	var returnsTo bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReturnsTo && e.To == localNode.ID {
			returnsTo = true
			break
		}
	}
	if !returnsTo {
		t.Fatal("expected EdgeReturnsTo from greet() to local msg")
	}
}

func TestRsDataflow_ReturnCallFieldPreservesCallee(t *testing.T) {
	src := []byte(`struct User { value: i32 }

fn source() -> User { User { value: 1 } }
fn wrapper() -> i32 { return source().value; }
`)
	result, err := NewRustExtractor().Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeReturnsTo {
			continue
		}
		from := basetypes.ToNodeFromID(edge.From)
		to := basetypes.ToNodeFromID(edge.To)
		if from.Name == "source" && to.Name == "wrapper" {
			return
		}
	}
	t.Fatal("expected returns_to from source to wrapper for return source().value")
}

func TestRsDataflow_SelfFieldReadResolvedOrigin(t *testing.T) {
	src := []byte(`struct VulnParent {}

impl VulnParent {
    fn exec(&self, cmd: &str) {}
}

struct VulnChild {
    parent: VulnParent,
}

struct InterfaceImpl {
    child: VulnChild,
}

impl InterfaceImpl {
    fn run(&self, cmd: &str) {
        self.child.parent.exec(cmd);
    }
}
`)
	extractor := NewRustExtractor()
	result, err := extractor.Extract("test.rs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	methodNode := findRustTestNode(result, basetypes.KindMethod, "run")
	fieldNode := findRustTestField(result, "InterfaceImpl", "child")
	if methodNode == nil {
		t.Fatal("expected method node 'run' not found")
	}
	if fieldNode == nil {
		t.Fatal("expected field node 'InterfaceImpl.child' not found")
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads || edge.From != methodNode.ID || edge.To != fieldNode.ID {
			continue
		}
		if edge.Origin != basetypes.OriginASTResolved {
			t.Fatalf("expected ast_resolved origin, got %q", edge.Origin)
		}
		if edge.Meta[basetypes.MetaReceiverType] != "InterfaceImpl" {
			t.Fatalf("expected receiver_type InterfaceImpl, got %#v", edge.Meta[basetypes.MetaReceiverType])
		}
		return
	}
	t.Fatal("expected reads edge from run to InterfaceImpl.child not found")
}

// findRustTestNode Finds a specified node in test results.
func findRustTestNode(result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, node := range result.Nodes {
		if node.Kind == kind && node.Name == name {
			return node
		}
	}
	return nil
}

// findRustTestField Finds a specified field node in test results.
func findRustTestField(result *basetypes.ExtractionResult, receiver string, name string) *basetypes.Node {
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindField || node.Name != name {
			continue
		}
		if node.Meta[basetypes.MetaReceiver] == receiver {
			return node
		}
	}
	return nil
}
