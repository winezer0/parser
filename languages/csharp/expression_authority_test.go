package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/csharp/lexical"
	shared "github.com/winezer0/parser/modelutils/lexical"
)

// TestCSharpExpressionAuthority distinguishes declared types from unproved identifiers.
func TestCSharpExpressionAuthority(t *testing.T) {
	for _, test := range []struct{ expression, want string }{
		{"item", "Alpha"}, {"missing", ""}, {"dyn", ""}, {"this", "User"}, {"base", ""},
		{"item.Next", "Alpha"}, {"item.Missing", ""}, {"item.Make()", "Alpha"},
		{"new Alpha()", "Alpha"}, {"(Alpha)item", "Alpha"}, {"item as Alpha", "Alpha"},
		{"(item)", "Alpha"}, {"42", ""}, {"Make()", "Alpha"},
		{"inferred", "Alpha"},
	} {
		t.Run(test.expression, func(t *testing.T) {
			source := `class Alpha { public Alpha Next; public Alpha Make() { return this; } }
class User { Alpha Make() { return new Alpha(); } object Run(Alpha item, dynamic dyn) { var inferred = Make(); return ` + test.expression + `; } }`
			root, src := csharpContractSyntax(t, source, "compilation_unit")
			result, err := NewCSharpExtractor().Extract("expressions.cs", src, nil)
			if err != nil {
				t.Fatal(err)
			}
			result.LexicalSnapshot = lexical.Build(root, src)
			if err := shared.Prepare(result); err != nil {
				t.Fatal(err)
			}
			context := newCSharpExpressionContext(src, result, root)
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindMethod && node.Name == "Run" {
					context.callerID = node.ID
				}
			}
			var expressionNode = root
			for _, node := range context.sites {
				if node.Content(src) == "Run" {
					body := node.Parent().ChildByFieldName("body")
					expressionNode = body.NamedChild(int(body.NamedChildCount()) - 1).Child(1)
				}
			}
			if got := context.valueType(expressionNode); got != test.want {
				t.Fatalf("type=%q want=%q", got, test.want)
			}
		})
	}
}

// TestCSharpGenericAndConflictingTypesCannotResolveBySpelling checks type-namespace occupancy.
func TestCSharpGenericAndConflictingTypesCannotResolveBySpelling(t *testing.T) {
	for _, source := range []string{
		`class Alpha { public void Execute() {} } class User { void Run<Alpha>(Alpha input) { input.Execute(); } }`,
		`using Alias = Alpha; using Alias = Beta; class User { void Run(Alias input) { input.Execute(); } }`,
		`class User { void Run(dynamic input) { input.Execute(); } }`,
		`class A { public class Box { public void Execute() {} } } class B { public class Box {} void Run(Box input) { input.Execute(); } }`,
		`class A { public class Box { public void Execute() {} } } class B { public class Box { void Run() { this.Execute(); } } }`,
	} {
		result, err := NewCSharpExtractor().Extract("types.cs", []byte(source), nil)
		if err != nil {
			t.Fatal(err)
		}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeCalls && (edge.Meta[basetypes.MetaReceiverType] != nil || basetypes.ToNodeFromID(edge.To).IsResolved) {
				t.Fatalf("uncertain type selected a definite target: %+v", edge)
			}
		}
	}
}

// TestCSharpMemberChainKeepsBaseBinding preserves exact value occupancy through member syntax.
func TestCSharpMemberChainKeepsBaseBinding(t *testing.T) {
	source := `class Item { public void Execute() {} } class Box { public Item Next; } class User { void Run(Box input) { input.Next.Execute(); } }`
	result, err := NewCSharpExtractor().Extract("chain.cs", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls {
			if edge.Meta[basetypes.MetaLexicalName] != "input" || edge.Meta[basetypes.MetaLexicalState] != string(basetypes.LexicalBound) {
				t.Fatalf("member chain lost base binding: %+v", edge.Meta)
			}
			return
		}
	}
	t.Fatal("missing member chain call")
}

// TestCSharpAmbiguousContainerRetainsExactValueLookup separates occupancy from dispatch.
func TestCSharpAmbiguousContainerRetainsExactValueLookup(t *testing.T) {
	source := `class A { public class Box { public void Execute() {} } } class B { public class Box {} void Run(Box input) { input.Execute(); } }`
	root, src := csharpContractSyntax(t, source, "compilation_unit")
	result, err := NewCSharpExtractor().Extract("ambiguous.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	context := newCSharpExpressionContext(src, result, root)
	for _, site := range context.sites {
		if site.Content(src) != "input" || site.Parent().Type() != "member_access_expression" {
			continue
		}
		lookup := context.lookup(site, "input", "")
		if lookup.State != basetypes.LexicalBound || lookup.Binding.Kind != basetypes.LexicalParameter {
			t.Fatalf("exact local lookup=%+v", lookup)
		}
		if got := context.valueType(site); got != "" {
			t.Fatalf("ambiguous source type=%q", got)
		}
		return
	}
	t.Fatal("missing input reference")
}
