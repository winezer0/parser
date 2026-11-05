package java

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	javaframework "github.com/winezer0/parser/languages/java/framework"
	"github.com/winezer0/parser/pipeline"
)

func TestJavaDataflow_LocalVarWithInitValueFlow(t *testing.T) {
	src := []byte(`public class Test {
    public void run() {
        int x = 42;
    }
}`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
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

func TestJavaDataflow_FullValueFlowCandidateScope(t *testing.T) {
	src := []byte(`public class Test {
    public String Driver(String input) {
        String value = input + "!";
        return value;
    }
    public String Other(String input) {
        String value = input + "?";
        return value;
    }
}`)
	baseOptions := pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true}}
	baseResult, err := NewJavaExtractorWithOptions(baseOptions).Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var driverID string
	for _, node := range baseResult.Nodes {
		if node.Kind == basetypes.KindMethod && node.Name == "Driver" {
			driverID = node.ID
			break
		}
	}
	if driverID == "" {
		t.Fatal("Driver method ID was not extracted")
	}
	result, err := NewJavaExtractorWithOptions(pipeline.FullValueFlowForCandidates(driverID)).Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := javaFlowEdgeCount(result.Edges, "input", "value"); got != 1 {
		t.Fatalf("candidate full-flow edge count = %d, want 1", got)
	}
}

func javaFlowEdgeCount(edges []*basetypes.Edge, fromName, toName string) int {
	count := 0
	for _, edge := range edges {
		if edge == nil || edge.Kind != basetypes.EdgeValueFlow {
			continue
		}
		if containsJavaFlowName(edge.From, fromName) && containsJavaFlowName(edge.To, toName) {
			count++
		}
	}
	return count
}

func containsJavaFlowName(id, name string) bool {
	return len(id) > len(name) && strings.Contains(id, name)
}

func TestJavaDataflow_AssignmentValueFlow(t *testing.T) {
	src := []byte(`public class Test {
    public void run() {
        int x = 1;
        x = 42;
    }
}`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	locals := map[int]*basetypes.Node{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal && node.Name == "x" {
			locals[node.StartLine] = node
		}
	}
	for line, expected := range map[int]string{3: "1", 4: "42"} {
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

func TestJavaDataflow_CallArgEdge(t *testing.T) {
	src := []byte(`public class Test {
    public int add(int a, int b) {
        return a + b;
    }
    public void run() {
        int result = add(10, 20);
    }
}`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var argEdge0, argEdge1, callerCallable bool
	callSites := map[basetypes.EdgeKind]map[string]bool{}
	for _, e := range result.Edges {
		if e.Line == 6 && (e.Kind == basetypes.EdgeCalls || e.Kind == basetypes.EdgeArgOf || e.Kind == basetypes.EdgeReturnsTo) {
			if id, _ := e.Meta[basetypes.MetaCallSiteID].(string); id != "" {
				if callSites[e.Kind] == nil {
					callSites[e.Kind] = map[string]bool{}
				}
				callSites[e.Kind][id] = true
			}
		}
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
	if !sharedJavaCallSite(callSites) {
		t.Fatalf("Java invocation identities differ: %+v", callSites)
	}
}

func TestJavaDataflow_RequestHelperBindsConcreteReturnValue(t *testing.T) {
	result, err := NewJavaExtractor().Extract("Handler.java", []byte(`import jakarta.servlet.http.HttpServletRequest;
class Handler {
  String handler(HttpServletRequest request) {
    String host = request.getParameter("host");
    return host;
  }
}`), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && edge.Meta[basetypes.MetaSemanticCategory] == javaframework.SemanticQueryGet && edge.Meta[basetypes.MetaCallerCallable] != "" {
			return
		}
	}
	t.Fatalf("missing request-helper returns_to binding: %#v", result.Edges)
}

func sharedJavaCallSite(values map[basetypes.EdgeKind]map[string]bool) bool {
	for id := range values[basetypes.EdgeCalls] {
		if values[basetypes.EdgeArgOf][id] && values[basetypes.EdgeReturnsTo][id] {
			return true
		}
	}
	return false
}

func TestJavaDataflow_ReturnStatementProducesValueFlow(t *testing.T) {
	src := []byte(`public class Test {
    public int identity(int v) {
        return v;
    }
}`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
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

func TestJavaDataflow_FlowFromParamToLocal(t *testing.T) {
	src := []byte(`public class Test {
    public void run(int input) {
        int x = input;
    }
}`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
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

func TestJavaDataflow_ExistingFieldReadWriteStillWorks(t *testing.T) {
	src := []byte(`public class User {
    private String name;
    public String getName() {
        return this.name;
    }
    public void setName(String n) {
        this.name = n;
    }
}`)
	extractor := NewJavaExtractor()
	result, err := extractor.Extract("test.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var fieldNode *basetypes.Node
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindField && n.Name == "name" {
			fieldNode = n
			break
		}
	}
	if fieldNode == nil {
		t.Fatal("expected field node 'name' not found")
	}
	var read, write bool
	for _, e := range result.Edges {
		if e.Kind == basetypes.EdgeReads && e.To == fieldNode.ID {
			read = true
		}
		if e.Kind == basetypes.EdgeWrites && e.To == fieldNode.ID {
			write = true
		}
	}
	if !read {
		t.Fatal("expected EdgeReads to name field (existing pass still works)")
	}
	if !write {
		t.Fatal("expected EdgeWrites to name field (existing pass still works)")
	}
}
