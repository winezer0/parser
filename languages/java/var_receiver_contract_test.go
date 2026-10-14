package java

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaVarReceiverKeepsConstructorType checks inferred local receiver evidence.
func TestJavaVarReceiverKeepsConstructorType(t *testing.T) {
	src := []byte(`class Worker { int x; void ping() {} }
class Use {
 int run() {
  var worker = new Worker();
  worker.ping();
  return worker.x;
 }
}`)
	result, err := NewJavaExtractor().Extract("Use.java", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	call, field := false, false
	var reads []string
	var fields []string
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindField {
			fields = append(fields, node.TypeName+"::"+node.Name)
		}
	}
	for _, edge := range result.Edges {
		if edge == nil {
			continue
		}
		if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "ping" {
			if edge.Meta[basetypes.MetaReceiverType] == "Worker" {
				call = true
			}
		}
		if edge.Kind == basetypes.EdgeReads {
			reads = append(reads, edge.To)
			if basetypes.ToNodeFromID(edge.To).Name == "x" {
				field = true
			}
		}
	}
	if !call || !field {
		t.Fatalf("inferred receiver facts: call=%v field=%v; reads=%#v fields=%#v", call, field, reads, fields)
	}
}

// TestJavaVarUnknownInitializerDoesNotGuessField checks unresolved inferred locals.
func TestJavaVarUnknownInitializerDoesNotGuessField(t *testing.T) {
	src := []byte(`class Worker { int x; }
class Use {
 Worker make() { return new Worker(); }
 int run() {
  var worker = make();
  return worker.x;
 }
}`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("Use.java", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge != nil && edge.Kind == basetypes.EdgeReads && basetypes.ToNodeFromID(edge.To).Name == "x" {
					t.Errorf("unknown var initializer falsely resolved Worker.x: %s", edge.To)
				}
			}
		})
	}
}

// TestJavaNestedCreationDoesNotTypeOuterVar checks that only a direct initializer supplies a var type.
func TestJavaNestedCreationDoesNotTypeOuterVar(t *testing.T) {
	src := []byte(`class Worker { int x; void ping() {} }
class Use {
 Object factory(Worker value) { return value; }
 void run() {
  var target = factory(new Worker());
  target.ping();
  int value = target.x;
 }
}`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("Use.java", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			foundCall := false
			for _, edge := range result.Edges {
				if edge == nil {
					continue
				}
				to := basetypes.ToNodeFromID(edge.To)
				if edge.Kind == basetypes.EdgeCalls && edge.Line == 6 && to.Name == "ping" {
					foundCall = true
					if edge.Meta[basetypes.MetaReceiverType] == "Worker" {
						t.Fatalf("nested constructor typed target as Worker: %+v", edge)
					}
				}
				if edge.Kind == basetypes.EdgeReads && edge.Line == 7 && to.Name == "x" && !basetypes.IsUnresolvedTarget(edge.To) {
					t.Fatalf("nested constructor resolved target.x: %+v", edge)
				}
			}
			if !foundCall {
				t.Fatal("missing target.ping call")
			}
		})
	}
}

// TestJavaGenericVarReceiverKeepsConstructedType checks a directly constructed generic receiver.
func TestJavaGenericVarReceiverKeepsConstructedType(t *testing.T) {
	const source = `class Box<T> { int x; }
class Use {
 int run() {
  var box = new Box<String>();
  return box.x;
 }
}`
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{{"default", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.opts).Extract("generic-var.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			fieldID := ""
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" && node.TypeName == "Box" {
					fieldID = node.ID
				}
			}
			if fieldID == "" {
				t.Fatal("missing Box.x declaration")
			}
			count := 0
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReads && edge.Line == 5 && edge.To == fieldID {
					count++
				}
			}
			if count != 1 {
				t.Errorf("Box.x reads=%d, want one", count)
			}
		})
	}
}
