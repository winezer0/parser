package c_lang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

func TestCDataflow_LocalVarValueFlow(t *testing.T) {
	src := []byte(`int run() {
    int x = 42;
    return x;
}

`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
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

func TestCDataflow_AssignmentReusesLocal(t *testing.T) {
	src := []byte(`int run() {
    int x = 1;
    x = 42;
    return x;
}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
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

func TestCDataflow_CallArgEdge(t *testing.T) {
	src := []byte(`int add(int a, int b) {
    return a + b;
}
int run() {
    int result = add(10, 20);
    return result;
}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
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

func TestCDataflow_ReturnStatementProducesValueFlow(t *testing.T) {
	src := []byte(`int identity(int v) {
    return v;
}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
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
		t.Fatal("expected EdgeValueFlow from identity return value to owner")
	}
}

func TestCDataflow_FlowFromParamToLocal(t *testing.T) {
	src := []byte(`void run(int input) {
    int x = input;
}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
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

func TestCDataflow_CallReturnsToLocal(t *testing.T) {
	src := []byte(`char* greet() {
    return "hello";
}
void run() {
    char* msg = greet();
}
`)
	extractor := NewCExtractor()
	result, err := extractor.Extract("test.c", src, nil)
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

// TestCFullValueFlowExpressionSources checks complex expressions are exclusive to full flow.
func TestCFullValueFlowExpressionSources(t *testing.T) {
	tests := []struct {
		name, declaration, expression, source string
	}{
		{name: "binary", declaration: "int x = 2;", expression: "x + 1", source: "x"},
		{name: "conditional", declaration: "int x = 2;", expression: "x ? x : 0", source: "x"},
		{name: "unary", declaration: "int x = 2;", expression: "-x", source: "x"},
		{name: "cast", declaration: "int x = 2;", expression: "(int)x", source: "x"},
		{name: "subscript", declaration: "int x[2];", expression: "x[0]", source: "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte("void run(void) {\n" + tt.declaration + "\nint y = " + tt.expression + ";\n}\n")
			for _, mode := range []struct {
				name    string
				options pipeline.ExtractOptions
				want    bool
			}{
				{name: "base", options: pipeline.DefaultExtractOptions(), want: false},
				{name: "full", options: pipeline.FullValueFlowOptions(), want: true},
			} {
				t.Run(mode.name, func(t *testing.T) {
					result, err := NewCExtractorWithOptions(mode.options).Extract("flow.c", source, nil)
					if err != nil {
						t.Fatal(err)
					}
					var sourceID, targetID string
					for _, node := range result.Nodes {
						if node.Kind != basetypes.KindLocal {
							continue
						}
						if node.Name == tt.source {
							sourceID = node.ID
						}
						if node.Name == "y" {
							targetID = node.ID
						}
					}
					if sourceID == "" || targetID == "" {
						t.Fatalf("missing locals source=%q target=%q", sourceID, targetID)
					}
					found := false
					for _, edge := range result.Edges {
						if edge.Kind == basetypes.EdgeValueFlow && edge.From == sourceID && edge.To == targetID {
							found = true
						}
					}
					want := mode.want && tt.name != "subscript"
					if found != want {
						t.Errorf("value flow from %s to y = %v, want %v", tt.source, found, want)
					}
				})
			}
		})
	}
}

// TestCFullValueFlowHonorsEdgeBudget checks C's full-flow candidate is truncated explicitly.
func TestCFullValueFlowHonorsEdgeBudget(t *testing.T) {
	options := pipeline.FullValueFlowOptions()
	options.MaxFullValueFlowEdges = 1
	source := []byte(`void run(void) {
    int x, y;
    int z = x + y;
}
`)
	result, err := NewCExtractorWithOptions(options).Extract("budget.c", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.FullValueFlow.ValueFlowEdgeCount != 1 || !result.FullValueFlow.EdgeBudgetHit {
		t.Fatalf("full flow stats = %#v, want one edge and budget hit", result.FullValueFlow)
	}
	for _, report := range result.Quality.StageReports {
		if report.Stage == basetypes.StageFullValueFlow {
			if report.Status != basetypes.StageStatusPartial || !report.Truncated {
				t.Fatalf("full flow report = %#v, want partial/truncated", report)
			}
			return
		}
	}
	t.Fatal("missing full value flow stage report")
}

// TestCValueFlowUsesLexicalBinding checks parameter/local identity across a nested shadow.
func TestCValueFlowUsesLexicalBinding(t *testing.T) {
	source := []byte(`void run(int x) {
    int before = x;
    {
        int x = 2;
        int middle = x;
    }
    int after = x;
}
`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCExtractorWithOptions(mode.options).Extract("flow_shadow.c", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			var paramID, shadowID string
			targets := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindParam && node.Name == "x" {
					paramID = node.ID
				}
				if node.Kind == basetypes.KindLocal && node.Name == "x" {
					shadowID = node.ID
				}
				if node.Kind == basetypes.KindLocal {
					targets[node.Name] = node.ID
				}
			}
			want := map[string]string{targets["before"]: paramID, targets["middle"]: shadowID, targets["after"]: paramID}
			if len(want) != 3 || paramID == "" || shadowID == "" {
				t.Fatalf("missing binding nodes: param=%q shadow=%q targets=%#v", paramID, shadowID, targets)
			}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeValueFlow {
					continue
				}
				from, ok := want[edge.To]
				if !ok {
					continue
				}
				if edge.From != from {
					t.Errorf("flow to %q from %q, want %q", edge.To, edge.From, from)
				}
				delete(want, edge.To)
			}
			if len(want) != 0 {
				t.Errorf("missing flows to targets: %#v", want)
			}
		})
	}
}
