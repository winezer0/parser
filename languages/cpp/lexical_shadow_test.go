package cpp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestCppBlockShadowRestoresOuterReceiver checks lexical receiver lookup across blocks.
func TestCppBlockShadowRestoresOuterReceiver(t *testing.T) {
	src := []byte(`class A { public: int value; }; class B { public: int value; };
void run(A a) {
    int before = a.value;
    { B a; int inner = a.value; }
    int after = a.value;
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCppExtractorWithOptions(mode.options).Extract("Shadow.cpp", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			fields := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "value" {
					receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
					fields[receiver] = node.ID
				}
			}
			if fields["A"] == "" || fields["B"] == "" {
				t.Fatalf("fields=%v", fields)
			}
			want := map[int]string{3: fields["A"], 4: fields["B"], 5: fields["A"]}
			seen := map[int]bool{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReads || want[edge.Line] == "" {
					continue
				}
				seen[edge.Line] = true
				if edge.To != want[edge.Line] {
					t.Errorf("line %d target=%q, want %q", edge.Line, edge.To, want[edge.Line])
				}
			}
			if len(seen) != 3 {
				t.Fatalf("reads=%v", seen)
			}
		})
	}
}

// TestCppAutoShadowDoesNotReuseParameterType checks unknown local type evidence.
func TestCppAutoShadowDoesNotReuseParameterType(t *testing.T) {
	const source = `class A { public: int value; };
void run(A item) {
    int before = item.value;
    { auto item = 42; int inner = item.value; }
    int after = item.value;
}`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()},
		{"full_only", fullOnly},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCppExtractorWithOptions(mode.opts).Extract("auto_shadow.cpp", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			field := ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "value" {
					field = node.ID
				}
			}
			if field == "" {
				t.Fatal("missing A.value field")
			}
			seen := map[int]string{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReads && edge.Line >= 3 && edge.Line <= 5 {
					seen[edge.Line] = edge.To
				}
			}
			if seen[3] != field || seen[5] != field || seen[4] == field {
				t.Fatalf("field reads=%v, want outer A.value and no inner A.value", seen)
			}
		})
	}
}

// TestCppNestedFieldReadUsesDeclaredFieldType checks a chained member receiver.
func TestCppNestedFieldReadUsesDeclaredFieldType(t *testing.T) {
	const source = `class Child { public: int value; };
class Parent { public: Child next; };
int read(Parent parent) { return parent.next.value; }
void write(Parent parent) { parent.next.value = 2; }`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewCppExtractorWithOptions(mode.opts).Extract("nested_field.cpp", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			owner, next, value := "", "", ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "read" {
					owner = node.ID
				}
				if node.Kind == basetypes.KindField && node.Name == "next" && node.TypeName == "Parent" {
					next = node.ID
				}
				if node.Kind == basetypes.KindField && node.Name == "value" && node.TypeName == "Child" {
					value = node.ID
				}
			}
			if owner == "" || next == "" || value == "" {
				t.Fatalf("owner=%q next=%q value=%q", owner, next, value)
			}
			seen := map[string]bool{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReads && edge.From == owner && edge.Line == 3 {
					seen[edge.To] = true
				}
			}
			if !seen[next] || !seen[value] || len(seen) != 2 {
				t.Fatalf("reads=%v, want Parent.next and Child.value", seen)
			}
			writes := map[string]bool{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeWrites && edge.Line == 4 {
					writes[edge.To] = true
				}
			}
			if !writes[value] || len(writes) != 1 {
				t.Fatalf("writes=%v, want Child.value", writes)
			}
		})
	}
}

// TestCppNestedFieldCallUsesDeclaredFieldType checks a method on a field value.
func TestCppNestedFieldCallUsesDeclaredFieldType(t *testing.T) {
	const source = `class Child { public: int run() { return 1; } };
class Parent { public: Child next; };
int invoke(Parent parent) { return parent.next.run(); }`
	result, err := NewCppExtractor().Extract("nested_call.cpp", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owner, method := "", ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "invoke" {
			owner = node.ID
		}
		if node.Kind == basetypes.KindMethod && node.Name == "run" && node.TypeName == "Child" {
			method = node.ID
		}
	}
	if owner == "" || method == "" {
		t.Fatalf("owner=%q method=%q", owner, method)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.From == owner && edge.Line == 3 && edge.To == method {
			return
		}
	}
	t.Fatal("missing resolved Child.run call")
}
