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

// TestJavaFieldLocalReceiverIsOwnerScoped rejects file-wide local type leakage.
func TestJavaFieldLocalReceiverIsOwnerScoped(t *testing.T) {
	source := []byte(`class A { int x; }
class B { int x; }
class Use {
  int first() { A p = new A(); return p.x; }
  int second() { B p = new B(); return p.x; }
}`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("local_owners.java", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			fields := map[string]string{}
			owners := map[string]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" {
					fields[node.TypeName] = node.ID
				}
				if node.Kind == basetypes.KindMethod && (node.Name == "first" || node.Name == "second") {
					owners[node.Name] = node.ID
				}
			}
			if fields["A"] == "" || fields["B"] == "" || owners["first"] == "" || owners["second"] == "" {
				t.Fatalf("missing field or callable nodes: fields=%#v owners=%#v", fields, owners)
			}
			want := map[int]struct{ owner, field string }{
				4: {owner: owners["first"], field: fields["A"]},
				5: {owner: owners["second"], field: fields["B"]},
			}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReads {
					continue
				}
				if expected, ok := want[edge.Line]; ok && basetypes.ToNodeFromID(edge.To).Name == "x" {
					seen[edge.Line]++
					if edge.From != expected.owner || edge.To != expected.field {
						t.Errorf("line %d read = %#v, want owner %q field %q", edge.Line, edge, expected.owner, expected.field)
					}
				}
			}
			if seen[4] != 1 || seen[5] != 1 {
				t.Errorf("field reads = %#v, want one per method", seen)
			}
		})
	}
}

// TestJavaCompoundAndUpdateFieldAccesses require both directions at each site.
func TestJavaCompoundAndUpdateFieldAccesses(t *testing.T) {
	source := []byte(`class Box { int x; }
class Use {
  void run(Box p) {
    p.x += 1;
    p.x++;
  }
}`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("compound.java", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := map[int]map[basetypes.EdgeKind]int{}
			for _, edge := range result.Edges {
				if edge.Line != 4 && edge.Line != 5 || basetypes.ToNodeFromID(edge.To).Name != "x" {
					continue
				}
				if seen[edge.Line] == nil {
					seen[edge.Line] = map[basetypes.EdgeKind]int{}
				}
				seen[edge.Line][edge.Kind]++
			}
			for _, line := range []int{4, 5} {
				if seen[line][basetypes.EdgeReads] != 1 || seen[line][basetypes.EdgeWrites] != 1 {
					t.Errorf("line %d field facts = %#v, want one read and one write", line, seen[line])
				}
			}
		})
	}
}

// TestJavaFieldReadBeforeLocalDeclarationIsUnresolved rejects a later binding.
func TestJavaFieldReadBeforeLocalDeclarationIsUnresolved(t *testing.T) {
	source := []byte(`class A { int x; }
class Use {
  void run() {
    int y = p.x;
    A p = new A();
  }
}`)
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("later.java", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeReads && edge.Line == 4 && basetypes.ToNodeFromID(edge.To).Name == "x" {
					t.Fatalf("read bound to a later declaration: %#v", edge)
				}
			}
		})
	}
}

// TestJavaFieldLexicalScopeAcrossFlowModes checks block lifetime and same-line callable ownership.
func TestJavaFieldLexicalScopeAcrossFlowModes(t *testing.T) {
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			for _, tc := range []struct {
				name, source string
				want         map[int]struct{ owner, field string }
			}{
				{name: "block_exit_and_field_shadow", source: `class A { int x; }
class B { int x; }
class Use {
 B p;
 int run() {
  { A p = new A(); int a = p.x; }
  return p.x;
 }
}`, want: map[int]struct{ owner, field string }{28: {"run", "A"}, 10: {"run", "B"}}},
				{name: "same_line_nested_methods", source: `class A { int x; }
class B { int x; }
class Use { int outer(A p) { class Inner { int inner(B p) { return p.x; } } return p.x; } }`, want: map[int]struct{ owner, field string }{68: {"inner", "B"}, 84: {"outer", "A"}}},
				{name: "for_initializer_lifetime", source: `class A { int x; }
class B { int x; }
class Use {
 B p;
 int run() {
  for (A p = new A(); false;) { int a = p.x; }
  return p.x;
 }
}`, want: map[int]struct{ owner, field string }{41: {"run", "A"}, 10: {"run", "B"}}},
				{name: "enhanced_for_lifetime", source: `class A { int x; }
class B { int x; }
class Use {
 B p;
 int run(A[] items) {
  for (A p : items) { int a = p.x; }
  return p.x;
 }
}`, want: map[int]struct{ owner, field string }{31: {"run", "A"}, 10: {"run", "B"}}},
			} {
				t.Run(tc.name, func(t *testing.T) {
					result, err := NewJavaExtractorWithOptions(mode.options).Extract("lexical.java", []byte(tc.source), nil)
					if err != nil {
						t.Fatal(err)
					}
					javaAssertScopedFieldReads(t, result, tc.want)
				})
			}
		})
	}
}

// TestJavaLambdaFieldOwnerAcrossFlowModes checks captured receiver facts after closure creation.
func TestJavaLambdaFieldOwnerAcrossFlowModes(t *testing.T) {
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "structural", options: pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}},
		{name: "base", options: pipeline.DefaultExtractOptions()},
		{name: "full", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			for _, tc := range []struct {
				name, source string
				want         map[int]struct{ owner, field string }
			}{
				{name: "captured_parameter", source: `class A { int x; }
class Use {
 int outer(A p) { java.util.function.Supplier<Integer> f = () -> p.x; return f.get(); }
}`, want: map[int]struct{ owner, field string }{66: {"closure", "A"}}},
				{name: "typed_lambda_parameter", source: `class A { int x; }
class B { int x; }
class Use {
 int outer(B p) { java.util.function.Function<A,Integer> f = (A q) -> q.x; return p.x; }
}`, want: map[int]struct{ owner, field string }{71: {"closure", "A"}, 83: {"outer", "B"}}},
			} {
				t.Run(tc.name, func(t *testing.T) {
					result, err := NewJavaExtractorWithOptions(mode.options).Extract("lambda.java", []byte(tc.source), nil)
					if err != nil {
						t.Fatal(err)
					}
					javaAssertScopedFieldReads(t, result, tc.want)
				})
			}
		})
	}
}

// javaAssertScopedFieldReads checks exact owner, target, and source columns.
func javaAssertScopedFieldReads(t *testing.T, result *basetypes.ExtractionResult, want map[int]struct{ owner, field string }) {
	t.Helper()
	fields := map[string]string{}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindField && node.Name == "x" {
			fields[node.TypeName] = node.ID
		}
		if node.Kind == basetypes.KindMethod || node.Kind == basetypes.KindFunction {
			owners[node.Name] = node.ID
		}
		if node.Kind == basetypes.KindClosure {
			owners["closure"] = node.ID
		}
	}
	seen := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeReads || basetypes.ToNodeFromID(edge.To).Name != "x" {
			continue
		}
		wantSite, ok := want[edge.SourceCol]
		if !ok {
			t.Errorf("unexpected field read: %#v", edge)
			continue
		}
		seen[edge.SourceCol]++
		if edge.From != owners[wantSite.owner] || edge.To != fields[wantSite.field] || edge.SourceFile == "" {
			t.Errorf("field read at column %d = %#v, want owner %q field %q", edge.SourceCol, edge, owners[wantSite.owner], fields[wantSite.field])
		}
	}
	for col := range want {
		if seen[col] != 1 {
			t.Errorf("column %d has %d reads, want 1", col, seen[col])
		}
	}
}

// TestJavaNestedSameNameClassFieldsKeepOwners rejects sibling nested class leakage.
func TestJavaNestedSameNameClassFieldsKeepOwners(t *testing.T) {
	source := []byte(`class A { int x; }
class B { int x; }
class OuterA {
 class Inner {
  A p;
  int read() { A q = this.p; return p.x; }
 }
}
class OuterB {
 class Inner {
  B p;
  int read() { B q = this.p; return p.x; }
 }
}`)
	for _, mode := range []struct {
		name string
		opts pipeline.ExtractOptions
	}{
		{name: "default", opts: pipeline.DefaultExtractOptions()},
		{name: "full", opts: pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewJavaExtractorWithOptions(mode.opts).Extract("Nested.java", source, nil)
			if err != nil {
				t.Fatal(err)
			}
			fields := map[string]string{}
			innerFields := map[int]string{}
			owners := map[int]string{}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindField && node.Name == "x" {
					fields[node.TypeName] = node.ID
				}
				if node.Kind == basetypes.KindField && node.Name == "p" {
					innerFields[node.StartLine] = node.ID
				}
				if node.Kind == basetypes.KindMethod && node.Name == "read" {
					owners[node.StartLine] = node.ID
				}
			}
			want := map[int]string{6: fields["A"], 12: fields["B"]}
			if fields["A"] == "" || fields["B"] == "" || innerFields[5] == "" || innerFields[11] == "" || owners[6] == "" || owners[12] == "" {
				t.Fatalf("missing nodes: fields=%v inner=%v owners=%v", fields, innerFields, owners)
			}
			seen := map[int]bool{}
			seenDirect := map[int]bool{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReads || want[edge.Line] == "" {
					continue
				}
				if basetypes.ToNodeFromID(edge.To).Name == "p" {
					seenDirect[edge.Line] = true
					direct := map[int]string{6: innerFields[5], 12: innerFields[11]}
					if edge.From != owners[edge.Line] || edge.To != direct[edge.Line] {
						t.Errorf("line %d direct field read=%#v, want field %q", edge.Line, edge, direct[edge.Line])
					}
					continue
				}
				if basetypes.ToNodeFromID(edge.To).Name != "x" {
					continue
				}
				seen[edge.Line] = true
				if edge.From != owners[edge.Line] || edge.To != want[edge.Line] {
					t.Errorf("line %d field read=%#v, want owner %q field %q", edge.Line, edge, owners[edge.Line], want[edge.Line])
				}
			}
			if !seen[6] || !seen[12] || !seenDirect[6] || !seenDirect[12] {
				t.Errorf("missing nested reads: fields=%v direct=%v", seen, seenDirect)
			}
		})
	}
}

// TestJavaLoopBindingGrammar verifies the AST fields used for loop-local receivers.
func TestJavaLoopBindingGrammar(t *testing.T) {
	const source = "class Use { void run(A[] items) { for (A p = new A(); false;) { p.x++; } for (A q : items) { q.x++; } } }"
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
		switch node.Type() {
		case "for_statement":
			for i := 0; i < int(node.NamedChildCount()); i++ {
				if node.NamedChild(i).Type() == "local_variable_declaration" {
					seen["for_initializer"] = true
				}
			}
		case "enhanced_for_statement":
			name := node.ChildByFieldName("name")
			typeNode := node.ChildByFieldName("type")
			seen["enhanced_name_type"] = name != nil && typeNode != nil && name.Content([]byte(source)) == "q" && typeNode.Content([]byte(source)) == "A"
		}
		return true
	})
	if !seen["for_initializer"] || !seen["enhanced_name_type"] {
		t.Fatalf("loop AST fields = %#v", seen)
	}
}
