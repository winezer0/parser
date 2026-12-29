package java

import (
	"fmt"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaFullOnlyComplexArguments checks expression sources without BaseValueFlow.
func TestJavaFullOnlyComplexArguments(t *testing.T) {
	src := []byte(`class Box { int x; }
class Use {
 int take(int v) { return v; }
 int run(Box box, int n) {
  take((n));
  take(n + box.x);
  take(n > 0 ? n : box.x);
  take((int) box.x);
  return box.x;
 }
}`)
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaExtractorWithOptions(options).Extract("Use.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantLines := map[int]bool{5: false, 6: false, 7: false, 8: false}
	fieldSource := false
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeArgOf || basetypes.ToNodeFromID(edge.To).Name != "take" {
			continue
		}
		if edge.Meta[basetypes.MetaArgIndex] != 1 {
			t.Errorf("arg index=%v at line %d", edge.Meta[basetypes.MetaArgIndex], edge.Line)
		}
		if _, ok := wantLines[edge.Line]; ok {
			wantLines[edge.Line] = true
		}
		if edge.Line >= 6 && edge.Line <= 8 && edge.From == javaAccessReadID(t, result, edge.Line, "x") {
			fieldSource = true
		}
	}
	for line, found := range wantLines {
		if !found {
			t.Errorf("missing full flow argument at line %d", line)
		}
	}
	if !fieldSource {
		t.Error("missing field source from complex argument")
	}
}

// TestJavaSameLineCallsKeepComplexArgument distinguishes two call sites by column.
func TestJavaSameLineCallsKeepComplexArgument(t *testing.T) {
	source := []byte("class Use {\n void sink(int v) {}\n void run(int x) { sink(x); sink(x + 1); }\n}")
	line := " void run(int x) { sink(x); sink(x + 1); }"
	secondCol := strings.LastIndex(line, "sink(") + 1
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{"full", pipeline.FullValueFlowOptions()},
		{"full_only", func() pipeline.ExtractOptions {
			opts := pipeline.FullValueFlowOptions()
			opts.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
			return opts
		}()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.opts).Extract("same_line_calls.java", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[string]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || edge.Line != 3 || edge.SourceCol != secondCol {
					continue
				}
				if edge.Meta[basetypes.MetaArgIndex] != 1 || basetypes.ToNodeFromID(edge.To).Name != "sink" {
					t.Fatalf("second call argument = %#v", edge)
				}
				seen[basetypes.ToNodeFromID(edge.From).Name]++
			}
			if seen["x"] != 1 || seen["1"] != 1 {
				t.Fatalf("second call sources = %#v, want x and 1", seen)
			}
		})
	}
}

// TestJavaFullOnlyLiteralAndReceiverSources checks value endpoints without BaseValueFlow.
func TestJavaFullOnlyLiteralAndReceiverSources(t *testing.T) {
	src := []byte(`class Box { int value; }
class Use {
 int count;
 Box box;
 void sink(Object value) {}
 Object source() { return null; }
 void run() {
  sink(new Box());
  sink("text");
  sink(0xA);
  sink(true);
  sink(null);
  sink(this);
  sink(source());
 }
}`)
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaExtractorWithOptions(options).Extract("Use.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	start := strings.Index(string(src), "source());")
	want := map[int]string{8: "Box", 9: "text", 10: "0xA", 11: "true", 12: "null", 13: "count", 14: fmt.Sprintf("$call_result@%d:%d", start, start+len("source()"))}
	boundResult := ""
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeReturnsTo && edge.Line == 14 && basetypes.ToNodeFromID(edge.From).Name == "source" {
			boundResult = edge.To
			if edge.SourceCol == 0 || edge.Meta[basetypes.MetaCallerCallable] == "" {
				t.Fatalf("nested result lacks invocation ownership: %+v", edge)
			}
		}
	}
	if boundResult == "" {
		t.Fatal("nested source result lacks a returns_to binding")
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeArgOf || basetypes.ToNodeFromID(edge.To).Name != "sink" {
			continue
		}
		if name, ok := want[edge.Line]; ok && basetypes.ToNodeFromID(edge.From).Name == name {
			if edge.Line == 14 && edge.From != boundResult {
				t.Fatalf("sink argument bypasses bound result: %+v", edge)
			}
			delete(want, edge.Line)
		}
	}
	if len(want) != 0 {
		t.Errorf("missing FullValueFlow sources: %v", want)
	}
}
