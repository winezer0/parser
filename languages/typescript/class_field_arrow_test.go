package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestTSClassFieldArrowKeepsStaticThis checks lexical receivers in field initializers.
func TestTSClassFieldArrowKeepsStaticThis(t *testing.T) {
	src := []byte(`class InstanceService { run(): void {} }
class StaticService { run(): void {} }
class Holder {
  service: InstanceService;
  static service: StaticService;
  run = () => this.service.run();
  static runStatic = () => this.service.run();
}`)
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("class-field-arrow.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			var classID string
			closures := map[int]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindType && node.Name == "Holder" {
					classID = node.ID
				}
				if node.Kind == basetypes.KindClosure {
					closures[node.StartLine] = node.ID
				}
			}
			if classID == "" || closures[6] == "" || closures[7] == "" {
				t.Fatalf("missing class or closure: class=%q closures=%v", classID, closures)
			}
			owned := map[int]bool{}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeMemberOf && edge.To == classID && (edge.From == closures[6] || edge.From == closures[7]) {
					owned[edge.Line] = true
				}
			}
			if !owned[6] || !owned[7] {
				t.Fatalf("missing closure-to-class ownership: %v", owned)
			}
			want := map[int]string{6: "InstanceService", 7: "StaticService"}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls || edge.Meta[basetypes.MetaReceiver] != "this.service" {
					continue
				}
				expected, ok := want[edge.Line]
				if !ok {
					continue
				}
				if edge.Meta[basetypes.MetaReceiverType] != expected {
					t.Fatalf("line %d receiver type = %v, want %q", edge.Line, edge.Meta[basetypes.MetaReceiverType], expected)
				}
				delete(want, edge.Line)
			}
			if len(want) != 0 {
				t.Fatalf("missing calls: %v", want)
			}
		})
	}
}

// TestTSClassFieldArrowCapturesOuterBinding checks field closure capture facts.
func TestTSClassFieldArrowCapturesOuterBinding(t *testing.T) {
	src := []byte("const outside = 1;\nclass Holder { run = () => outside; }")
	result, err := NewTypeScriptExtractor().Extract("field-capture.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
	}
	if closureID == "" {
		t.Fatal("missing field closure")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures && edge.From == closureID && edge.Meta[basetypes.MetaName] == "outside" {
			return
		}
	}
	t.Fatal("missing outside capture for class field arrow")
}

// TestTSClassFieldArrowOwnsJSX checks render facts inside field closures.
func TestTSClassFieldArrowOwnsJSX(t *testing.T) {
	src := []byte("class Header {}\nclass Page { render = () => <Header />; }")
	result, err := NewTypeScriptExtractor().Extract("field-render.tsx", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var closureID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure {
			closureID = node.ID
		}
	}
	if closureID == "" {
		t.Fatal("missing field closure")
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeRendersChild && edge.From == closureID && basetypes.ToNodeFromID(edge.To).Name == "Header" && edge.Line == 2 {
			return
		}
	}
	t.Fatal("missing Header render from class field closure")
}

// TestTSNestedClassFieldClosureOwnsJSX checks nested render ownership.
func TestTSNestedClassFieldClosureOwnsJSX(t *testing.T) {
	src := []byte(`class Header {}
class Page {
  render = function() {
    return (() => <Header />)();
  };
}`)
	result, err := NewTypeScriptExtractor().Extract("nested-field-render.tsx", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var innerID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindClosure && node.StartLine == 4 {
			innerID = node.ID
		}
	}
	if innerID == "" {
		t.Fatal("missing nested class field closure")
	}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeRendersChild || basetypes.ToNodeFromID(edge.To).Name != "Header" {
			continue
		}
		if edge.From != innerID || edge.Line != 4 {
			t.Fatalf("Header render owner=%q line=%d, want %q line 4", edge.From, edge.Line, innerID)
		}
		return
	}
	t.Fatal("missing nested Header render")
}

// TestTSNamedNestedClassFieldArrowRendersOnce keeps named arrow ownership unique.
func TestTSNamedNestedClassFieldArrowRendersOnce(t *testing.T) {
	src := []byte(`class Header {}
class Page {
  render = function() {
    const inner = () => <Header />;
    return inner();
  };
}`)
	result, err := NewTypeScriptExtractor().Extract("named-field-render.tsx", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var innerID string
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && node.Name == "inner" {
			innerID = node.ID
		}
	}
	if innerID == "" {
		t.Fatal("missing named inner arrow")
	}
	count := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeRendersChild || basetypes.ToNodeFromID(edge.To).Name != "Header" {
			continue
		}
		if edge.From != innerID {
			t.Fatalf("Header render owner=%q, want %q", edge.From, innerID)
		}
		count++
	}
	if count != 1 {
		t.Fatalf("Header render count=%d, want 1", count)
	}
}

// TestTSClassFieldArrowFullOnlyFlows checks parameter and implicit return flow.
func TestTSClassFieldArrowFullOnlyFlows(t *testing.T) {
	src := []byte("function sink(value: string): string { return value; }\nclass Holder { run = (input: string) => sink(input); }")
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}, {"full_only", fullOnly}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractorWithOptions(mode.opts).Extract("field-flow.ts", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			var closureID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindClosure {
					closureID = node.ID
				}
			}
			if closureID == "" {
				t.Fatal("missing field closure")
			}
			argument, returns := 0, 0
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeArgOf && edge.Line == 2 && basetypes.ToNodeFromID(edge.From).Name == "input" && basetypes.ToNodeFromID(edge.To).Name == "sink" && edge.Meta[basetypes.MetaArgIndex] == 1 {
					argument++
				}
				if edge.Kind == basetypes.EdgeReturnsTo && edge.Line == 2 && edge.To == closureID && basetypes.ToNodeFromID(edge.From).Name == "sink" {
					returns++
				}
			}
			if argument != 1 || returns != 1 {
				t.Fatalf("argument=%d returns=%d", argument, returns)
			}
		})
	}
}
