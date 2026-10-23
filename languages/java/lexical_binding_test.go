package java

import (
	"context"
	"testing"

	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsitter"
	javaGrammar "github.com/winezer0/parser/tsitter/java"
)

// TestJavaCatchResourceGrammar records the declaration AST shapes used by lexical binding.
func TestJavaCatchResourceGrammar(t *testing.T) {
	const source = "class Use { void run() { try (Inside r = new Inside()) { r.x++; } catch (Inside e) { e.x++; } } }"
	parser := tsitter.NewParser()
	defer parser.Close()
	if err := parser.SetLanguage(javaGrammar.GetLanguage()); err != nil {
		t.Fatal(err)
	}
	tree, err := parser.ParseCtx(context.Background(), nil, []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	defer tree.Close()
	seen := map[string]bool{}
	javasyntax.Walk(tree.RootNode(), func(node *tsitter.Node) bool {
		if node.Type() != "resource" && node.Type() != "catch_formal_parameter" {
			return true
		}
		name := node.ChildByFieldName("name")
		typeNode := node.ChildByFieldName("type")
		if typeNode == nil && node.Type() == "catch_formal_parameter" {
			typeNode = node.NamedChild(0)
		}
		if name == nil || typeNode == nil {
			t.Errorf("%s declaration lacks name/type: %s", node.Type(), node.String())
			return true
		}
		seen[node.Type()] = true
		return true
	})
	if !seen["resource"] || !seen["catch_formal_parameter"] {
		t.Fatalf("missing declaration grammar nodes: %#v", seen)
	}
}

// TestJavaCatchAndResourceBindings checks lexical access and capture in every flow mode.
func TestJavaCatchAndResourceBindings(t *testing.T) {
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "default", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			for _, tc := range []struct {
				name, source, binding     string
				inside, captured, outside int
			}{
				{name: "catch", binding: "e", source: `class Inside extends Exception { int x; }
class Outside { int x; }
class Use {
 Outside e;
 void run() {
  try { throw new Inside(); } catch (Inside e) {
   int a = e.x; consume(e);
   java.util.function.Supplier<Integer> f = () -> e.x;
  }
  int b = e.x; consume(e);
 }
 void consume(Object value) {}
}`, inside: 7, captured: 8, outside: 10},
				{name: "resource", binding: "r", source: `class Inside implements AutoCloseable { int x; public void close() {} }
class Outside { int x; }
class Use {
 Outside r;
 void run() {
  try (Inside r = new Inside()) {
   int a = r.x; consume(r);
   java.util.function.Supplier<Integer> f = () -> r.x;
  }
  int b = r.x; consume(r);
 }
 void consume(Object value) {}
}`, inside: 7, captured: 8, outside: 10},
			} {
				t.Run(tc.name, func(t *testing.T) {
					result, err := NewJavaExtractorWithOptions(mode.options).Extract(tc.name+".java", []byte(tc.source), nil)
					if err != nil {
						t.Fatal(err)
					}
					method := javaCallableTestID(t, result, basetypes.KindMethod, "run")
					closure := javaCallableTestID(t, result, basetypes.KindClosure, "")
					binding := javaCallableTestID(t, result, basetypes.KindLocal, tc.binding)
					javaAssertLocalOwner(t, result, binding, method, closure)
					javaAssertEdge(t, result, basetypes.EdgeCaptures, closure, binding)
					if mode.name != "structural" {
						javaAssertArgCaller(t, result, binding, method, closure)
					}
					fields := map[string]string{}
					for _, node := range result.Nodes {
						if node.Kind == basetypes.KindField && node.Name == "x" {
							fields[node.TypeName] = node.ID
						}
					}
					if fields["Inside"] == "" || fields["Outside"] == "" {
						t.Fatalf("missing fields: %#v", fields)
					}
					for _, site := range []struct {
						line, col     int
						owner, target string
					}{
						{tc.inside, 12, method, fields["Inside"]},
						{tc.captured, 51, closure, fields["Inside"]},
						{tc.outside, 11, method, fields["Outside"]},
					} {
						javaAssertAccessSite(t, result, basetypes.EdgeReads, site.line, site.col, site.owner, site.target)
					}
				})
			}
		})
	}
}

// TestJavaCapturedReceiverMutation checks a legal write through a captured object.
func TestJavaCapturedReceiverMutation(t *testing.T) {
	const source = `class Box { int x; }
class Use {
 void run() {
  Box box = new Box();
  Runnable task = () -> { box.x++; };
 }
}`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "default", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("captured-write.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			method := javaCallableTestID(t, result, basetypes.KindMethod, "run")
			closure := javaCallableTestID(t, result, basetypes.KindClosure, "")
			box := javaCallableTestID(t, result, basetypes.KindLocal, "box")
			field := javaCallableTestID(t, result, basetypes.KindField, "x")
			javaAssertLocalOwner(t, result, box, method, closure)
			javaAssertEdge(t, result, basetypes.EdgeCaptures, closure, box)
			javaAssertAccessSite(t, result, basetypes.EdgeReads, 5, 27, closure, field)
			javaAssertAccessSite(t, result, basetypes.EdgeWrites, 5, 27, closure, field)
		})
	}
}

// TestJavaResourceLifetime excludes a resource from catch and finally bindings.
func TestJavaResourceLifetime(t *testing.T) {
	const source = `class Resource implements AutoCloseable { int x; public void close() {} }
class Outside { int x; }
class Use {
 Outside r;
 void run() {
  try (Resource r = new Resource()) { int a = r.x; }
  catch (Exception e) { int b = r.x; }
  finally { int c = r.x; }
 }
}`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "default", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("resource-lifetime.java", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			method := javaCallableTestID(t, result, basetypes.KindMethod, "run")
			fields := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" {
					fields[node.TypeName] = node.ID
				}
			}
			if fields["Resource"] == "" || fields["Outside"] == "" {
				t.Fatalf("missing field identities: %#v", fields)
			}
			javaAssertAccessSite(t, result, basetypes.EdgeReads, 6, 47, method, fields["Resource"])
			javaAssertAccessSite(t, result, basetypes.EdgeReads, 7, 33, method, fields["Outside"])
			javaAssertAccessSite(t, result, basetypes.EdgeReads, 8, 21, method, fields["Outside"])
		})
	}
}

// TestJavaResourceCaptureInSelectedFullFlow retains lexical facts with only one selected callable.
func TestJavaResourceCaptureInSelectedFullFlow(t *testing.T) {
	const source = `class Resource implements AutoCloseable { int x; public void close() {} }
class Use {
 void run() {
  try (Resource r = new Resource()) {
   java.util.function.Supplier<Integer> f = () -> r.x;
  }
 }
}`
	base, err := NewJavaExtractor().Extract("resource-candidate.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	closure := javaCallableTestID(t, base, basetypes.KindClosure, "")
	options := pipeline.FullValueFlowForCandidates(closure)
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewJavaExtractorWithOptions(options).Extract("resource-candidate.java", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	method := javaCallableTestID(t, result, basetypes.KindMethod, "run")
	resource := javaCallableTestID(t, result, basetypes.KindLocal, "r")
	field := javaCallableTestID(t, result, basetypes.KindField, "x")
	javaAssertLocalOwner(t, result, resource, method, closure)
	javaAssertEdge(t, result, basetypes.EdgeCaptures, closure, resource)
	javaAssertFlowEdge(t, result, field, closure)
	if result.FullValueFlow.ExecutedCandidateCount != 1 {
		t.Errorf("executed candidates = %d, want 1", result.FullValueFlow.ExecutedCandidateCount)
	}
}

// TestJavaFlowScopeRestoresShadowsOnly keeps outer assignments across nested blocks.
func TestJavaFlowScopeRestoresShadowsOnly(t *testing.T) {
	scope := newJavaFlowScope()
	scope.bindings["outer"] = []string{"old"}
	scope.types["outer"] = "Outer"
	scope.push()
	scope.declare("inner", "inner-id", "Inner")
	scope.bindings["outer"] = []string{"new"}
	scope.pop()
	if got := scope.bindings["outer"]; len(got) != 1 || got[0] != "new" {
		t.Fatalf("outer assignment lost: %#v", got)
	}
	if _, exists := scope.bindings["inner"]; exists {
		t.Fatal("inner declaration leaked past block exit")
	}
	scope.push()
	scope.declare("outer", "shadow-id", "Shadow")
	scope.pop()
	if got := scope.bindings["outer"]; len(got) != 1 || got[0] != "new" || scope.types["outer"] != "Outer" {
		t.Fatalf("shadow restoration = %#v, type %q", got, scope.types["outer"])
	}
}

// javaAssertAccessSite checks a unique exact access relation at one source line.
func javaAssertAccessSite(t *testing.T, result *basetypes.ExtractionResult, kind basetypes.EdgeKind, line, col int, owner, target string) {
	t.Helper()
	count := 0
	for _, edge := range result.Edges {
		if edge.Kind != kind || edge.Line != line || basetypes.ToNodeFromID(edge.To).Name != "x" {
			continue
		}
		count++
		if edge.From != owner || edge.To != target || edge.SourceCol != col {
			t.Errorf("%s at %d:%d = %q -> %q at col %d, want %q -> %q", kind, line, col, edge.From, edge.To, edge.SourceCol, owner, target)
		}
	}
	if count != 1 {
		t.Errorf("%s at line %d count = %d, want 1", kind, line, count)
	}
}
