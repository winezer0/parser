package python

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestPyDataflow_LocalVarValueFlow(t *testing.T) {
	src := []byte(`def run():
    x = 42
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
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

func TestPyDataflow_LiteralSourceUsesParserContext(t *testing.T) {
	src := []byte(`def run():
    x = 42
`)
	pc := &basetypes.ParserContext{
		Workspace: &basetypes.WorkspaceContext{
			RepoPrefix:  "repo-a",
			WorkspaceID: "ws-1",
			ProjectID:   "proj-1",
			ScopeID:     "scope-1",
		},
	}
	result, err := NewPythonExtractor().Extract("test.py", src, pc)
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

	for _, e := range result.Edges {
		if e.Kind != basetypes.EdgeValueFlow || e.To != localNode.ID {
			continue
		}
		if strings.Contains(e.From, "ScopeID:scope-1") {
			return
		}
	}
	t.Fatalf("expected context-aware literal EdgeValueFlow to %q", localNode.ID)
}

// TestPyDataflow_AssignmentVersions separates sequential write values at their actual tokens.
func TestPyDataflow_AssignmentVersions(t *testing.T) {
	src := []byte(`def run():
    x = 1
    x = 42
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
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

func TestPyDataflow_CallArgEdge(t *testing.T) {
	src := []byte(`def add(a, b):
    return a + b

def run():
    result = add(10, 20)
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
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
		t.Fatal("expected EdgeArgOf with arg_index=1 for literal 10")
	}
	if !argEdge1 {
		t.Fatal("expected EdgeArgOf with arg_index=2 for literal 20")
	}
	if !callerCallable {
		t.Fatal("expected caller_callable on arg_of")
	}
}

func TestPyDataflow_RequestHelperBindsConcreteReturnValue(t *testing.T) {
	result, err := NewPythonExtractor().Extract("handler.py", []byte(`def handler(request):
    host = request.args.get("host")
    return host
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && edge.Meta[basetypes.MetaSemanticCategory] == pySemanticQueryGet && edge.Meta[basetypes.MetaCallerCallable] != "" {
			return
		}
	}
	t.Fatalf("missing request-helper returns_to binding: %#v", result.Edges)
}

func TestPyDataflow_ReturnStatementProducesValueFlow(t *testing.T) {
	src := []byte(`def identity(v):
    return v
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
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

func TestPyDataflow_FlowFromParamToLocal(t *testing.T) {
	src := []byte(`def run(input):
    x = input
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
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

func TestPyDataflow_CallReturnsToLocal(t *testing.T) {
	src := []byte(`def greet(name):
    return name

def run(name):
    msg = greet(name)
`)
	extractor := NewPythonExtractor()
	result, err := extractor.Extract("test.py", src, nil)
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
	callSites := map[basetypes.EdgeKind]map[string]bool{}
	for _, e := range result.Edges {
		if e.Line == 5 && (e.Kind == basetypes.EdgeCalls || e.Kind == basetypes.EdgeArgOf || e.Kind == basetypes.EdgeReturnsTo) {
			if id, _ := e.Meta[basetypes.MetaCallSiteID].(string); id != "" {
				if callSites[e.Kind] == nil {
					callSites[e.Kind] = map[string]bool{}
				}
				callSites[e.Kind][id] = true
			}
		}
		if e.Kind == basetypes.EdgeReturnsTo && e.To == localNode.ID {
			returnsTo = true
		}
	}
	if !returnsTo {
		t.Fatal("expected EdgeReturnsTo from greet() to local msg")
	}
	if !sharedPyCallSite(callSites) {
		t.Fatalf("Python invocation identities differ: %+v", callSites)
	}
}

func sharedPyCallSite(values map[basetypes.EdgeKind]map[string]bool) bool {
	for id := range values[basetypes.EdgeCalls] {
		if values[basetypes.EdgeArgOf][id] && values[basetypes.EdgeReturnsTo][id] {
			return true
		}
	}
	return false
}
