package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppFullOnlySimpleArgumentKeepsSource checks a call when base flow is disabled.
func TestCppFullOnlySimpleArgumentKeepsSource(t *testing.T) {
	const source = `void sink(int value) {}
void run(int item) { sink(item); }
`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCppExtractorWithOptions(options).Extract("full_call.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	paramID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "item" {
			paramID = node.ID
		}
	}
	if paramID == "" {
		t.Fatal("missing item parameter")
	}
	count := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Line != 2 {
			continue
		}
		count++
		to := basetypes.ToNodeFromID(edge.To)
		if edge.From != paramID || to.Name != "sink" || edge.Meta[basetypes.MetaArgIndex] != 1 {
			t.Errorf("full-only argument=%#v target=%#v", edge, to)
		}
	}
	if count != 1 {
		t.Fatalf("full-only arg_of count=%d, want 1", count)
	}
}

// TestCppFullOnlyCallResultKeepsReturnEdge checks assignment from a call.
func TestCppFullOnlyCallResultKeepsReturnEdge(t *testing.T) {
	const source = `int produce() { return 1; }
void run() { int output = produce(); }
`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCppExtractorWithOptions(options).Extract("full-result.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	outputID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindLocal && node.Name == "output" {
			outputID = node.ID
		}
	}
	if outputID == "" {
		t.Fatal("missing output local")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && edge.To == outputID && edge.Line == 2 {
			return
		}
	}
	t.Fatal("missing full-only returns_to for call result")
}

// TestCppFullOnlyDefaultedParameterKeepsSource checks defaulted parameter binding.
func TestCppFullOnlyDefaultedParameterKeepsSource(t *testing.T) {
	const source = `void sink(int value) {}
void run(int item = 42) { sink(item); }
`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCppExtractorWithOptions(options).Extract("default-call.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	paramID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "item" {
			paramID = node.ID
		}
	}
	if paramID == "" {
		t.Fatal("missing defaulted parameter")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.Line == 2 && edge.From == paramID {
			if to := basetypes.ToNodeFromID(edge.To); to.Name == "sink" && edge.Meta[basetypes.MetaArgIndex] == 1 {
				return
			}
		}
	}
	t.Fatal("missing full-only arg_of from defaulted parameter")
}

// TestCppFullOnlyNestedMemberArgumentKeepsCallTarget checks nested method argument identity.
func TestCppFullOnlyNestedMemberArgumentKeepsCallTarget(t *testing.T) {
	const source = `class Child { public: void send(int value) {} };
class Parent { public: Child next; };
void run(Parent parent, int item) { parent.next.send(item); }`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewCppExtractorWithOptions(options).Extract("nested_argument.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, method, parameter := "", "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "run" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindMethod && node.Name == "send" && node.TypeName == "Child" {
			method = node.ID
		}
		if node.Kind == basetypes.KindParam && node.Name == "item" {
			parameter = node.ID
		}
	}
	if owner == "" || method == "" || parameter == "" {
		t.Fatalf("owner=%q method=%q parameter=%q", owner, method, parameter)
	}
	calls, arguments := 0, 0
	for _, edge := range result.Edges {
		if edge.Line != 3 {
			continue
		}
		if edge.Kind == basetypes.EdgeCalls && edge.From == owner && edge.To == method {
			calls++
		}
		if edge.Kind == basetypes.EdgeArgOf && edge.From == parameter {
			arguments++
			if edge.To != method || edge.Meta[basetypes.MetaArgIndex] != 1 {
				t.Errorf("nested method argument=%#v, want target %q", edge, method)
			}
		}
	}
	if calls != 1 || arguments != 1 {
		t.Fatalf("calls=%d arguments=%d, want one each", calls, arguments)
	}
}

// TestCppNestedMemberResultKeepsCallTarget checks argument and result facts in both flow modes.
func TestCppNestedMemberResultKeepsCallTarget(t *testing.T) {
	const source = `class Child { public: int send(int value) { return value; } };
class Parent { public: Child next; };
void run(Parent parent, int item) { int output = parent.next.send(item); }`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCppExtractorWithOptions(mode.opts).Extract("nested_result.cpp", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			method, item, output := "", "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindMethod && node.Name == "send" && node.TypeName == "Child" {
					method = node.ID
				}
				if node.Kind == basetypes.KindParam && node.Name == "item" {
					item = node.ID
				}
				if node.Kind == basetypes.KindLocal && node.Name == "output" {
					output = node.ID
				}
			}
			if method == "" || item == "" || output == "" {
				t.Fatalf("method=%q item=%q output=%q", method, item, output)
			}
			argument, returned := 0, 0
			for _, edge := range result.Edges {
				if edge.Line != 3 {
					continue
				}
				if edge.Kind == basetypes.EdgeArgOf && edge.From == item && edge.To == method {
					argument++
				}
				if edge.Kind == basetypes.EdgeReturnsTo && edge.From == method && edge.To == output {
					returned++
				}
			}
			if argument != 1 || returned != 1 {
				t.Fatalf("argument=%d returned=%d, want one each", argument, returned)
			}
		})
	}
}
