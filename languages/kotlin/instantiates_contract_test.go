package kotlin

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestKotlinConstructorInstantiation checks constructor structure independently of value flow.
func TestKotlinConstructorInstantiation(t *testing.T) {
	const source = `class Widget(val size: Int)
fun create(size: Int): Widget { return Widget(size) }
fun factory(size: Int): Widget { return create(size) }
fun closure(size: Int) { val make = { Widget(size) } }
`
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	structure := pipeline.ExtractOptions{DisabledStages: map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}}
	unselected := pipeline.FullValueFlowForCandidates("not-selected")
	unselected.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for name, options := range map[string]pipeline.ExtractOptions{"structure": structure, "default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full_only": fullOnly, "unselected": unselected} {
		t.Run(name, func(t *testing.T) {
			result, err := NewKotlinExtractorWithOptions(options).Extract("construct.kt", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			owners := map[string]*basetypes.Node{}
			for _, node := range result.Nodes {
				owners[node.ID] = node
			}
			seen := map[int]int{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeInstantiates {
					continue
				}
				seen[edge.Line]++
				if basetypes.ToNodeFromID(edge.To).Name != "Widget" {
					t.Errorf("unexpected target: %+v", edge)
				}
				owner := owners[edge.From]
				if owner == nil || (edge.Line == 2 && owner.Name != "create") || (edge.Line == 4 && owner.Kind != basetypes.KindClosure) {
					t.Errorf("wrong owner: %+v", edge)
				}
				line := strings.Split(source, "\n")[edge.Line-1]
				if edge.SourceCol != strings.Index(line, "Widget(size)")+1 {
					t.Errorf("wrong column: %+v", edge)
				}
				calls := 0
				for _, call := range result.Edges {
					if call.Kind == basetypes.EdgeCalls && call.From == edge.From && call.Line == edge.Line && call.SourceCol == edge.SourceCol && call.Meta[basetypes.MetaIsConstructor] == true {
						calls++
					}
				}
				if calls != 1 {
					t.Errorf("constructor call count=%d at %d", calls, edge.Line)
				}
			}
			if len(seen) != 2 || seen[2] != 1 || seen[4] != 1 {
				t.Fatalf("instantiates sites=%v", seen)
			}
		})
	}
}

// TestKotlinNamedFactoryIsNotInstantiation rejects capitalization as proof against a known function.
func TestKotlinNamedFactoryIsNotInstantiation(t *testing.T) {
	const source = "fun Factory(value: Int): Int = value\nfun caller() { Factory(1) }\n"
	result, err := NewKotlinExtractor().Extract("factory.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeInstantiates || edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaIsConstructor] == true {
			t.Fatalf("known function emitted as constructor: %+v", edge)
		}
	}
}

// TestKotlinUppercaseLocalCallableIsNotAnImportedAliasConstructor checks lexical name shadowing.
func TestKotlinUppercaseLocalCallableIsNotAnImportedAliasConstructor(t *testing.T) {
	const source = `import pkg.Factory as F
fun caller() {
    val F: () -> Unit = { }
    F()
}
`
	result, err := NewKotlinExtractor().Extract("alias-shadow.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, edge := range result.Edges {
		if edge.Line == 4 && edge.Kind == basetypes.EdgeInstantiates {
			t.Fatalf("shadowing local callable was classified as constructor: %+v", edge)
		}
	}
}

func TestKotlinImportedAliasHonorsCallableBindings(t *testing.T) {
	cases := []struct {
		name   string
		source string
		line   int
	}{
		{"function_parameter", "import pkg.Factory as F\nfun caller(F: () -> Unit) { F() }\n", 2},
		{"lambda_parameter", "import pkg.Factory as F\nfun caller() { listOf(1).forEach { F -> F() } }\n", 2},
		{"catch_parameter", "import pkg.Factory as F\nfun caller() { try { throw Exception() } catch (F: Exception) { F() } }\n", 2},
		{"lambda_local_restores_import", "import pkg.Factory as F\nfun caller() {\n    run { val F: () -> Unit = {}; F() }\n    F()\n}\n", 4},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for mode, options := range map[string]pipeline.ExtractOptions{
				"default": pipeline.DefaultExtractOptions(),
				"full":    pipeline.FullValueFlowOptions(),
			} {
				t.Run(mode, func(t *testing.T) {
					result, err := NewKotlinExtractorWithOptions(options).Extract("alias-shadow.kt", []byte(tc.source), nil)
					if err != nil {
						t.Fatal(err)
					}
					instantiations := 0
					lineText := strings.Split(tc.source, "\n")[tc.line-1]
					wantColumn := strings.LastIndex(lineText, "F()") + 1
					for _, edge := range result.Edges {
						if edge.Kind != basetypes.EdgeInstantiates {
							continue
						}
						if tc.name == "lambda_local_restores_import" && edge.Line == 3 && edge.SourceCol == strings.LastIndex(strings.Split(tc.source, "\n")[2], "F()")+1 {
							t.Errorf("lambda-local callable was classified as an imported constructor: %+v", edge)
						}
						if edge.Line == tc.line && edge.SourceCol == wantColumn {
							instantiations++
						}
					}
					want := 0
					if tc.name == "lambda_local_restores_import" {
						want = 1
					}
					if instantiations != want {
						t.Fatalf("imported alias instantiations=%d, want %d", instantiations, want)
					}
				})
			}
		})
	}
}

// TestKotlinConstructorFlowEndpoint retains argument and return facts at the constructor call.
func TestKotlinConstructorFlowEndpoint(t *testing.T) {
	const source = "class Widget(val size: Int)\nfun create(size: Int) { val result = Widget(size) }\n"
	fullOnly := pipeline.FullValueFlowOptions()
	fullOnly.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	for mode, options := range map[string]pipeline.ExtractOptions{"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions(), "full_only": fullOnly} {
		t.Run(mode, func(t *testing.T) {
			result, err := NewKotlinExtractorWithOptions(options).Extract("flow.kt", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			var call *basetypes.Edge
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && edge.Line == 2 {
					call = edge
				}
			}
			if call == nil {
				t.Fatal("constructor call missing")
			}
			args, returns := 0, 0
			for _, edge := range result.Edges {
				if edge.Line != 2 {
					continue
				}
				if edge.Kind == basetypes.EdgeArgOf {
					args++
					if edge.To != call.To || edge.Meta[basetypes.MetaArgIndex] != 1 || edge.SourceCol != call.SourceCol {
						t.Errorf("argument/call mismatch: %+v / %+v", edge, call)
					}
				}
				if edge.Kind == basetypes.EdgeReturnsTo {
					returns++
					if edge.From != call.To || basetypes.ToNodeFromID(edge.To).Name != "result" || edge.SourceCol != call.SourceCol {
						t.Errorf("return/call mismatch: %+v / %+v", edge, call)
					}
				}
			}
			if args != 1 || returns != 1 {
				t.Fatalf("arg_of=%d returns_to=%d", args, returns)
			}
		})
	}
}

// TestKotlinSameLineConstructorOwners checks independent declarations on one source line.
func TestKotlinSameLineConstructorOwners(t *testing.T) {
	const source = "class Box\nfun first() { Box() }; fun second() { Box() }\n"
	result, err := NewKotlinExtractor().Extract("same.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		owners[node.ID] = node.Name
	}
	seen := map[string]int{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeInstantiates {
			seen[owners[edge.From]]++
		}
	}
	if len(seen) != 2 || seen["first"] != 1 || seen["second"] != 1 {
		t.Fatalf("constructor owners=%v", seen)
	}
}
