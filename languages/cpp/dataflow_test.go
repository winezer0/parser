package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestCppDataflow_VariableDeclarationValueFlow(t *testing.T) {
	src := []byte(`int add(int a, int b) {
    int c = a;
    return c + b;
}
`)
	extractor := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	localNodes := make(map[string]string)
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal {
			localNodes[n.Name] = n.ID
		}
	}
	if _, ok := localNodes["c"]; !ok {
		t.Fatal("expected local node 'c' not found")
	}
	// Verify EdgeValueFlow exists (parameter a -> local variable c) a   c
	var valueFlowEdges int
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow {
			valueFlowEdges++
			if edge.To == localNodes["c"] {
				return
			}
		}
	}
	if valueFlowEdges < 1 {
		t.Fatalf("expected at least 1 EdgeValueFlow, got %d", valueFlowEdges)
	}
	// Verify parameter nodes a, b exist a, b
	paramA, paramB := false, false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindParam && n.Name == "a" {
			paramA = true
		}
		if n.Kind == basetypes.KindParam && n.Name == "b" {
			paramB = true
		}
	}
	if !paramA || !paramB {
		t.Fatal("expected param nodes a and b")
	}
}

func TestCppDataflow_ReturnsToFromCall(t *testing.T) {
	src := []byte(`int getValue() { return 42; }
void caller() {
    int x = getValue();
}
`)
	extractor := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.cpp", src, nil)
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
		t.Fatal("expected local node 'x'")
	}
	var returnsEdge *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && edge.To == localNode.ID {
			returnsEdge = edge
			break
		}
	}
	if returnsEdge == nil {
		t.Fatal("expected EdgeReturnsTo to local x for getValue() call")
	}
	if returnsEdge.Meta == nil {
		t.Fatal("expected meta on return edge")
	}
	target, _ := returnsEdge.Meta[basetypes.MetaCalleeTarget].(string)
	callee := result.EndpointIdentity(target)
	if callee.ID != target || callee.IsResolved || callee.Name != "getValue" || callee.NativeNodeID() != target {
		t.Fatalf("expected canonical extraction evidence for getValue, got %s", target)
	}
}

func TestCppDataflow_ReturnCallExpression(t *testing.T) {
	src := []byte(`int getValue() { return 42; }
int producer() {
    return getValue();
}
`)
	extractor := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var producerID string
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "producer" {
			producerID = n.ID
			break
		}
	}
	if producerID == "" {
		t.Fatal("expected function node 'producer'")
	}
	var returnsToOwner bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && edge.To == producerID {
			returnsToOwner = true
			break
		}
	}
	if !returnsToOwner {
		t.Fatal("expected EdgeReturnsTo to producer from return expression")
	}
}

func TestCppDataflow_AssignmentExpressionCreatesLocal(t *testing.T) {
	src := []byte(`void test() {
    int x;
    x = 42;
}
`)
	extractor := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	localX := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal && n.Name == "x" {
			localX = true
			break
		}
	}
	if !localX {
		t.Fatal("expected local node 'x'")
	}
}

// TestCppDataflow_ExprSourcesCallReturnsToLocal requires call-site returns without a callable shortcut.
func TestCppDataflow_ExprSourcesCallReturnsToLocal(t *testing.T) {
	src := []byte(`int triple(int v) { return v * 3; }
void run() {
    int a = triple(10);
}
`)
	extractor := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	// A callable-to-local shortcut would mix independent invocations.
	var valueFlowToLocal bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeValueFlow {
			for _, n := range result.Nodes {
				if n.Kind == basetypes.KindLocal && n.Name == "a" && edge.To == n.ID {
					valueFlowToLocal = true
				}
			}
		}
	}
	if valueFlowToLocal {
		t.Fatal("unexpected callable value-flow shortcut to local a")
	}
	// The return binding retains the invocation identity.
	var returnsToLocal bool
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo {
			for _, n := range result.Nodes {
				if n.Kind == basetypes.KindLocal && n.Name == "a" && edge.To == n.ID {
					if edge.Meta[basetypes.MetaCallerCallable] == "" || edge.Meta[basetypes.MetaCalleeTarget] == "" || edge.Line != 3 {
						t.Fatalf("incomplete call-site return binding: %#v", edge)
					}
					returnsToLocal = true
				}
			}
		}
	}
	if !returnsToLocal {
		t.Fatal("expected call-site EdgeReturnsTo to local a")
	}
}

func TestCppDataflow_MemberReadWriteWithUserDefinedType(t *testing.T) {
	src := []byte(`class Point {
public:
    int x;
    int y;
};
void move(Point* p) {
    p->x = 10;
    int val = p->y;
}
`)
	extractor := NewCppExtractorWithOptions(pipeline.FullValueFlowOptions())
	result, err := extractor.Extract("test.cpp", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var readCount, writeCount int
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReads {
			readCount++
		}
		if edge.Kind == basetypes.EdgeWrites {
			writeCount++
		}
	}
	if readCount < 1 {
		t.Fatalf("expected at least 1 EdgeReads, got %d", readCount)
	}
	if writeCount < 1 {
		t.Fatalf("expected at least 1 EdgeWrites, got %d", writeCount)
	}
}
