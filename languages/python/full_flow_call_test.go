package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonFullOnlyCallArgument keeps source ownership without base flow.
func TestPythonFullOnlyCallArgument(t *testing.T) {
	const source = `def sink(value):
    return value
def run(item):
    sink(item)
`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewPythonExtractorWithOptions(options).Extract("full_call.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, param := "", ""
	for _, node := range result.Nodes {
		if node == nil {
			continue
		}
		if node.Kind == basetypes.KindFunction && node.Name == "run" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindParam && node.Name == "item" {
			param = node.ID
		}
	}
	if owner == "" || param == "" {
		t.Fatalf("run/item IDs=%q/%q", owner, param)
	}
	count := 0
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeArgOf || edge.Line != 4 {
			continue
		}
		count++
		target := basetypes.ToNodeFromID(edge.To)
		if edge.From != param || edge.SourceFile != "full_call.py" || edge.SourceCol != 5 || edge.Meta[basetypes.MetaArgIndex] != 1 || edge.Meta[basetypes.MetaCallerCallable] != owner || target.NodeKind != basetypes.KindFunction || target.Name != "sink" {
			t.Errorf("full-only argument=%#v target=%#v", edge, target)
		}
	}
	if count != 1 {
		t.Errorf("arg_of=%d, want 1", count)
	}
}

// TestPythonLambdaInvocationResult retains the actual assignment result independently of callee resolution.
func TestPythonLambdaInvocationResult(t *testing.T) {
	const source = "def run(item):\n    action = lambda value: value\n    output = action(item)\n    return output\n"
	result, err := NewPythonExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("lambda.py", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && edge.Line == 3 && basetypes.ToNodeFromID(edge.To).Name == "output" {
			return
		}
	}
	t.Fatal("missing lambda invocation result at assignment")
}
