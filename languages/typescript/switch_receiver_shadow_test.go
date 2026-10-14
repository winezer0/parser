package typescript

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSSwitchLexicalWriteDoesNotReassignOuterReceiver checks case-local writes.
func TestTSSwitchLexicalWriteDoesNotReassignOuterReceiver(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use(kind: number) {
  let item: Alpha = new Alpha();
  switch (kind) {
    case 0: let item: Beta = new Beta(); item = new Beta(); break;
    default: item = new Beta();
  }
  item.run();
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("switch-receiver.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || edge.Line != 9 || basetypes.ToNodeFromID(edge.To).Method != "run" {
					continue
				}
				if edge.Meta[basetypes.MetaReceiverType] != "Alpha" {
					t.Fatalf("switch-local writes changed outer receiver: %#v", edge)
				}
				return
			}
			t.Fatal("missing receiver call after switch")
		})
	}
}

// TestTSSwitchCaseReceiverDoesNotBorrowOuterType checks shared case bindings.
func TestTSSwitchCaseReceiverDoesNotBorrowOuterType(t *testing.T) {
	src := []byte(`class Alpha { run(): void {} }
class Beta { run(): void {} }
function use(kind: number) {
  let item: Alpha = new Alpha();
  switch (kind) {
    case 0: let item: Beta = new Beta(); item.run(); break;
    default: item.run();
  }
  item.run();
}`)
	result, err := NewTypeScriptExtractor().Extract("switch-case-type.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{6: "Beta", 7: "", 9: "Alpha"}
	seen := map[int]bool{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Method != "run" {
			continue
		}
		expected, ok := want[edge.Line]
		if !ok {
			continue
		}
		actual, _ := edge.Meta[basetypes.MetaReceiverType].(string)
		if actual != expected {
			t.Fatalf("line %d receiver=%q, want %q: %#v", edge.Line, actual, expected, edge)
		}
		seen[edge.Line] = true
	}
	if len(seen) != len(want) {
		t.Fatalf("missing case/outer calls: %v", seen)
	}
}

// TestTSSwitchFieldReadsKeepCaseAndOuterTargets checks structural field endpoints.
func TestTSSwitchFieldReadsKeepCaseAndOuterTargets(t *testing.T) {
	src := []byte(`class Alpha { value = 1; }
class Beta { value = 2; }
function use(kind: number) {
  let item: Alpha = new Alpha();
  switch (kind) {
    case 0: let item: Beta = new Beta(); item.value; break;
    default: item.value;
  }
  item.value;
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("switch-field.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			fields := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "value" {
					fields[node.TypeName] = node.ID
				}
			}
			if fields["Alpha"] == "" || fields["Beta"] == "" {
				t.Fatalf("missing declared fields: %v", fields)
			}
			seen := map[int]bool{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReads || (edge.Line != 6 && edge.Line != 7 && edge.Line != 9) {
					continue
				}
				if edge.Line == 6 && edge.To != fields["Beta"] || edge.Line == 9 && edge.To != fields["Alpha"] || edge.Line == 7 && (edge.To == fields["Alpha"] || edge.To == fields["Beta"]) {
					t.Fatalf("line %d wrong field target: %#v", edge.Line, edge)
				}
				seen[edge.Line] = true
			}
			if !seen[6] || !seen[9] {
				t.Fatalf("missing field reads: %v", seen)
			}
		})
	}
}

// TestTSSwitchFieldWritesKeepCaseAndOuterTargets checks writes across lexical arms.
func TestTSSwitchFieldWritesKeepCaseAndOuterTargets(t *testing.T) {
	src := []byte(`class Alpha { value = 1; }
class Beta { value = 2; }
function use(kind: number) {
  let item: Alpha = new Alpha();
  switch (kind) {
    case 0: let item: Beta = new Beta(); item.value = 3; break;
    default: item.value = 4;
  }
  item.value = 5;
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("switch-write.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			fields := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "value" {
					fields[node.TypeName] = node.ID
				}
			}
			seen := map[int]bool{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeWrites || (edge.Line != 6 && edge.Line != 7 && edge.Line != 9) {
					continue
				}
				if edge.Line == 6 && edge.To != fields["Beta"] || edge.Line == 9 && edge.To != fields["Alpha"] || edge.Line == 7 && (edge.To == fields["Alpha"] || edge.To == fields["Beta"]) {
					t.Fatalf("line %d wrong field target: %#v", edge.Line, edge)
				}
				seen[edge.Line] = true
			}
			if !seen[6] || !seen[9] {
				t.Fatalf("missing known field writes: %v", seen)
			}
		})
	}
}

// TestTSSwitchFunctionBindingDoesNotBorrowOuterField checks lexical callable shadowing.
func TestTSSwitchFunctionBindingDoesNotBorrowOuterField(t *testing.T) {
	src := `class Outer { value = 1; }
function use(kind: number) {
  let item: Outer = new Outer();
  switch (kind) {
    case 0: DECL item.value; break;
    default: item.value;
  }
  item.value;
}`
	for _, declaration := range []string{"function item() {}", "class item {}"} {
		for _, mode := range []struct {
			name string
			opts pipeline.ExtractOptions
		}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
			t.Run(declaration+"/"+mode.name, func(t *testing.T) {
				result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("switch-function.ts", []byte(strings.Replace(src, "DECL", declaration, 1)), nil)
				if err != nil {
					t.Fatal(err)
				}
				var outerField string
				for _, node := range result.Nodes {
					if node.Kind == basetypes.KindField && node.Name == "value" && node.TypeName == "Outer" {
						outerField = node.ID
					}
				}
				if outerField == "" {
					t.Fatal("missing Outer.value")
				}
				outside := false
				for _, edge := range result.Edges {
					if edge.Kind != basetypes.EdgeReads || edge.To != outerField {
						continue
					}
					if edge.Line == 5 || edge.Line == 6 {
						t.Fatalf("switch function borrowed outer field: %#v", edge)
					}
					outside = outside || edge.Line == 8
				}
				if !outside {
					t.Fatal("missing post-switch Outer.value read")
				}
			})
		}
	}
}
