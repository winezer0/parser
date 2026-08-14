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
		if strings.Contains(e.From, "RepoPrefix:repo-a") &&
			strings.Contains(e.From, "WorkspaceID:ws-1") &&
			strings.Contains(e.From, "ProjectID:proj-1") {
			return
		}
	}
	t.Fatalf("expected context-aware literal EdgeValueFlow to %q", localNode.ID)
}

func TestPyDataflow_AssignmentReusesLocal(t *testing.T) {
	src := []byte(`def run():
    x = 1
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
		t.Fatal("expected EdgeArgOf with arg_index=0 for literal 10")
	}
	if !argEdge1 {
		t.Fatal("expected EdgeArgOf with arg_index=1 for literal 20")
	}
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
	src := []byte(`def greet():
    return "hello"

def run():
    msg = greet()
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
