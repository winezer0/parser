package javascript

import (
	"strings"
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
	var argEdge0, argEdge1, callerCallable bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeArgOf {
			if caller, _ := e.Meta[basetypes.MetaCallerCallable].(string); caller != "" {
				callerCallable = true
			}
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
		t.Fatal("expected EdgeArgOf with arg_index=1")
	}
	if !argEdge1 {
		t.Fatal("expected EdgeArgOf with arg_index=2")
	}
	if !callerCallable {
		t.Fatal("expected caller_callable on arg_of")
	}
}

func TestJSDataflow_RequestHelperBindsConcreteReturnValue(t *testing.T) {
	result, err := NewJavaScriptExtractor().Extract("handler.js", []byte(`function handler(req) {
  const host = req.query.get("host");
  return host;
}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && edge.Meta[basetypes.MetaSemanticCategory] == jsSemanticQueryGet && edge.Meta[basetypes.MetaCallerCallable] != "" {
			return
		}
	}
	t.Fatalf("missing request-helper returns_to binding: %#v", result.Edges)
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
		if edge.Kind == basetypes.EdgeValueFlow && basetypes.ToNodeFromID(edge.To).Name == "identity" {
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
	locals := map[int]*basetypes.Node{}
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal && n.Name == "x" {
			locals[n.StartLine] = n
		}
	}
	for line, expected := range map[int]string{2: "1", 3: "42"} {
		node := locals[line]
		if node == nil {
			t.Fatalf("missing assignment version at line %d", line)
		}
		var values []string
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeValueFlow && edge.To == node.ID {
				values = append(values, basetypes.ToNodeFromID(edge.From).Name)
			}
		}
		if len(values) != 1 || values[0] != expected {
			t.Fatalf("assignment line %d values=%v, want [%s]", line, values, expected)
		}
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
		if edge.Kind == basetypes.EdgeTypeCandidate && edge.From == cfg.ID && edge.To == serviceType.ID {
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

func TestJSDataflow_ConstructorTypeEmitsUnresolvedTypedAs(t *testing.T) {
	result, err := NewJavaScriptExtractor().Extract("main.js", []byte(`function run() {
    const child = new ExternalChild();
    child.exec();
}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	local := jsFindNode(result, basetypes.KindLocal, "child")
	if local == nil {
		t.Fatal("expected child local")
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeTypeCandidate || edge.From != local.ID {
			continue
		}
		target := basetypes.ToNodeFromID(edge.To)
		if target.Name == "ExternalChild" && basetypes.IsUnresolvedTarget(edge.To) {
			return
		}
	}
	t.Fatal("expected unresolved typed_as edge for cross-file constructor type")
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
	callSites := map[basetypes.EdgeKind]map[string]bool{}
	for _, edge := range result.Edges {
		if edge.Line == 5 && (edge.Kind == basetypes.EdgeCalls || edge.Kind == basetypes.EdgeArgOf || edge.Kind == basetypes.EdgeReturnsTo) {
			if id, _ := edge.Meta[basetypes.MetaCallSiteID].(string); id != "" {
				if callSites[edge.Kind] == nil {
					callSites[edge.Kind] = map[string]bool{}
				}
				callSites[edge.Kind][id] = true
			}
		}
		if edge.Kind == basetypes.EdgeReturnsTo && edge.To == valueID {
			continue
		}
	}
	if !sharedJSCallSite(callSites) {
		t.Fatalf("JavaScript invocation identities differ: %+v", callSites)
	}
}

func sharedJSCallSite(values map[basetypes.EdgeKind]map[string]bool) bool {
	for id := range values[basetypes.EdgeCalls] {
		if values[basetypes.EdgeArgOf][id] && values[basetypes.EdgeReturnsTo][id] {
			return true
		}
	}
	return false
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
		from := basetypes.ToNodeFromID(edge.From)
		to := basetypes.ToNodeFromID(edge.To)
		if from.Name == "source" && from.NodeKind == basetypes.KindFunction && to.Name == "driver" {
			return
		}
	}
	t.Fatal("expected returns_to from source to driver for return source().value")
}

func TestJSDataflow_PromiseAndChainedMemberReturnsTo(t *testing.T) {
	src := []byte(`async function source() { return { value: 1 }; }
async function driver() {
    const first = await source();
    const second = await source().value;
    return await source().load();
}`)
	result, err := NewJavaScriptExtractor().Extract("promise-chain.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	locals := map[string]string{}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindLocal {
			locals[node.Name] = node.ID
		}
	}
	for _, name := range []string{"first", "second"} {
		if locals[name] == "" {
			t.Fatalf("expected local %s", name)
		}
		found := false
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeReturnsTo || edge.To != locals[name] {
				continue
			}
			if basetypes.ToNodeFromID(edge.From).NodeKind == basetypes.KindFunction {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing returns_to for await/chained value %s", name)
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && basetypes.ToNodeFromID(edge.To).Name == "driver" {
			if strings.Contains(basetypes.ToNodeFromID(edge.From).Name, "load") && edge.Meta[basetypes.MetaReturnsToCall] == true && edge.SourceCol > 0 {
				return
			}
		}
	}
	t.Fatal("missing returns_to for chained async call returned by driver")
}

func TestJSDataflow_ConditionalTryCatchReturnsTo(t *testing.T) {
	src := []byte(`async function sourceA(input) { return input; }
async function sourceB(input) { return input; }
async function sourceC(input) { return input; }
async function driver(flag, input) {
    let value;
    try {
        value = await sourceA(input);
    } catch (err) {
        value = sourceB(input);
    }
    return flag ? value : await sourceC(value);
}`)
	result, err := NewJavaScriptExtractor().Extract("branch-flow.js", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	localValue := jsFindNode(result, basetypes.KindLocal, "value")
	if localValue == nil {
		t.Fatal("expected local value")
	}
	want := map[string]bool{"sourceA": false, "sourceB": false, "sourceC": false}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeReturnsTo {
			continue
		}
		from := basetypes.ToNodeFromID(edge.From)
		to := basetypes.ToNodeFromID(edge.To)
		if to.Name != "value" && to.Name != "driver" {
			continue
		}
		if _, ok := want[from.Name]; !ok {
			continue
		}
		if from.Name == "sourceC" && to.Name != "driver" {
			continue
		}
		if (from.Name == "sourceA" || from.Name == "sourceB") && to.ID != localValue.ID {
			continue
		}
		want[from.Name] = true
	}
	for name, found := range want {
		if !found {
			t.Errorf("missing returns_to from %s; edges=%#v", name, result.Edges)
		}
	}
}

func jsFindNode(result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) *basetypes.Node {
	for _, node := range result.Nodes {
		if node.Kind == kind && node.Name == name {
			return node
		}
	}
	return nil
}
