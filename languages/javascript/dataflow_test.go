package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestJSDataflow_LocalVarValueFlow(t *testing.T) {
	src := []byte(`function run() {
    let x = 42;
    return x;
}`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src, nil)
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
		t.Fatal("expected EdgeValueFlow to local x")
	}
}

func TestJSDataflow_CallArgEdges(t *testing.T) {
	src := []byte(`function add(a, b) {
    return a + b;
}
function run() {
    let r = add(10, 20);
}`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var argEdge0, argEdge1 bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeArgOf {
			idx, _ := e.Meta[basetypes.MetaArgIndex].(int)
			if idx == 0 {
				argEdge0 = true
			}
			if idx == 1 {
				argEdge1 = true
			}
		}
	}
	if !argEdge0 {
		t.Fatal("expected EdgeArgOf with arg_index=0")
	}
	if !argEdge1 {
		t.Fatal("expected EdgeArgOf with arg_index=1")
	}
}

func TestJSDataflow_ParamToLocalFlow(t *testing.T) {
	src := []byte(`function identity(v) {
    let x = v;
    return x;
}`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src, nil)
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
		t.Fatal("expected EdgeValueFlow from param to local x")
	}
}

func TestJSDataflow_DirectReturnUsesValueFlow(t *testing.T) {
	result, err := NewJavaScriptExtractor().Extract("test.js", []byte(`function identity(value) {
    return value;
}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow && basetypes.ParseToNode(edge.To).Name == "identity" {
			return
		}
	}
	t.Fatal("expected direct return value_flow to identity")
}

func TestJSDataflow_AssignmentFlow(t *testing.T) {
	src := []byte(`function run() {
    let x = 1;
    x = 42;
}`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src, nil)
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
	var valueFlowCount int
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeValueFlow && e.To == localNode.ID {
			valueFlowCount++
		}
	}
	if valueFlowCount < 2 {
		t.Fatalf("expected 2 EdgeValueFlow to x (init + assign), got %d", valueFlowCount)
	}
}

func TestJSDataflow_MemberReadFromExplicitField(t *testing.T) {
	src := []byte(`class Box {
    value = 0;
    getValue() {
        return this.value;
    }
}`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var fieldNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "value" {
			fieldNode = n
			break
		}
	}
	if fieldNode == nil {
		t.Fatal("expected field node 'value'")
	}
	var read bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReads && e.To == fieldNode.ID {
			read = true
			break
		}
	}
	if !read {
		t.Fatal("expected EdgeReads to value field")
	}
}

func TestJSDataflow_ConstructorTypeFeedsCallableResolution(t *testing.T) {
	src := []byte(`class ServiceConfig {
    getHost() {
        return "localhost";
    }
}
function useConfig() {
    const cfg = new ServiceConfig();
    const h = cfg.getHost();
    return h;
}`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	cfg := jsFindNode(result, basetypes.KindLocal, "cfg")
	hostMethod := jsFindNode(result, basetypes.KindMethod, "getHost")
	serviceType := jsFindNode(result, basetypes.KindType, "ServiceConfig")
	if cfg == nil || hostMethod == nil || serviceType == nil {
		t.Fatal("expected cfg local, getHost method and ServiceConfig type")
	}
	var hasTypedAs, hasResolvedReturn bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeTypedAs && edge.From == cfg.ID && edge.To == serviceType.ID {
			hasTypedAs = true
		}
		if edge.Kind == basetypes.EdgeReturnsTo && edge.From == hostMethod.ID {
			hasResolvedReturn = true
		}
	}
	if !hasTypedAs {
		t.Fatal("expected cfg typed_as ServiceConfig")
	}
	if !hasResolvedReturn {
		t.Fatal("expected cfg.getHost returns_to from resolved method")
	}
}

func TestJSCalls_MemberCallCarriesReceiverMeta(t *testing.T) {
	src := []byte(`class Service {
    run(cmd) {}
}
function main(cmd) {
    const svc = new Service();
    svc.run(cmd);
}`)
	extractor := NewJavaScriptExtractor()
	result, err := extractor.Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || edge.Line != 6 {
			continue
		}
		if edge.Meta[basetypes.MetaReceiver] == "svc" {
			return
		}
	}
	t.Fatal("expected member call receiver meta")
}

func TestJSDataflow_AsyncAwaitReturnsTo(t *testing.T) {
	src := []byte(`async function source(input) {
    return input;
}
async function driver(input) {
    const value = await source(input);
    return value;
}`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var valueID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal && node.Name == "value" {
			valueID = node.ID
			break
		}
	}
	if valueID == "" {
		t.Fatal("expected local node value")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && edge.To == valueID {
			return
		}
	}
	t.Fatal("expected returns_to edge for await source()")
}

func TestJSDataflow_ReturnCallMemberPreservesCallee(t *testing.T) {
	src := []byte(`function source() { return { value: 1 }; }
function driver() {
    return source().value;
}`)
	result, err := NewJavaScriptExtractor().Extract("test.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReturnsTo || edge.To == "" {
			continue
		}
		from := basetypes.ParseToNode(edge.From)
		to := basetypes.ParseToNode(edge.To)
		if from.Name == "source" && from.NodeKind == basetypes.KindFunction && to.Name == "driver" {
			return
		}
	}
	t.Fatal("expected returns_to from source to driver for return source().value")
}

func jsFindNode(result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, node := range result.Nodes {
		if node.Kind == kind && node.Name == name {
			return node
		}
	}
	return nil
}
