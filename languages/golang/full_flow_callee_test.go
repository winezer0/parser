package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsemitter"
)

// TestGoFullOnlyCalleeFormsKeepArgumentTargets verifies generic, method, and imported call targets.
func TestGoFullOnlyCalleeFormsKeepArgumentTargets(t *testing.T) {
	const source = `package sample
import "fmt"
func generic[T any](value T) {}
type named[T ~string] string
type worker interface{ Process(string) }
func run(input string, target worker) {
	generic[string](input)
	_ = named[string](input)
	target.Process(input)
	fmt.Println(input)
}`
	options := pipeline.FullValueFlowOptions()
	options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
	result, err := NewGoExtractorWithOptions(options).Extract("callee-forms.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	inputID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "input" {
			inputID = node.ID
			break
		}
	}
	if inputID == "" {
		t.Fatal("missing input parameter")
	}
	seen := map[string]bool{}
	converted := false
	targets := []string{}
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.From != inputID || edge.Meta[basetypes.MetaArgIndex] != 1 {
			continue
		}
		target := result.EdgeTargetIdentity(edge)
		targets = append(targets, edge.To)
		switch target.Name {
		case "generic", "Process", "Println":
			seen[target.Name] = true
		case "named":
			converted = true
		}
	}
	for _, name := range []string{"generic", "Process", "Println"} {
		if !seen[name] {
			t.Fatalf("missing full-only argument target %q in %v, targets=%v", name, seen, targets)
		}
	}
	if converted {
		t.Fatalf("generic type conversion became a call target: %v", targets)
	}
}

// TestGoBaseFlowGenericCallKeepsArgumentTarget verifies default extraction recognizes generic calls.
func TestGoBaseFlowGenericCallKeepsArgumentTarget(t *testing.T) {
	const source = `package sample
func genericValue[T any](value T) {}
func run(input string) { genericValue[string](input) }`
	result, err := NewGoExtractor().Extract("generic-base.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	inputID := ""
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindParam && node.Name == "input" {
			inputID = node.ID
		}
	}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeArgOf && edge.From == inputID && result.EdgeTargetIdentity(edge).Name == "genericValue" {
			return
		}
	}
	t.Fatal("missing default-flow generic call argument")
}

// TestGoQualifiedGenericCallKeepsImportedArgumentTarget verifies package-qualified generic calls retain argument targets.
func TestGoQualifiedGenericCallKeepsImportedArgumentTarget(t *testing.T) {
	const source = `package sample
import "slices"
func run(values []string, target string) int {
	return slices.Index[[]string](values, target)
}`
	for _, test := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "default"},
		{name: "full_only", options: pipeline.ExtractOptions{EnabledStages: map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(test.options).Extract("qualified-generic.go", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || result.EdgeTargetIdentity(edge).Name != "Index" {
					continue
				}
				to := result.EdgeTargetIdentity(edge)
				if to.PkgName != "slices" || edge.Meta[basetypes.MetaArgIndex] == nil {
					t.Fatalf("Index target = %#v, metadata = %#v", to, edge.Meta)
				}
				found++
			}
			if found != 2 {
				t.Fatalf("Index arg_of edges = %d, want 2", found)
			}
		})
	}
}

// TestGoAliasedGenericCallKeepsCanonicalImportedTarget verifies generic calls use the imported package path instead of its local alias.
func TestGoAliasedGenericCallKeepsCanonicalImportedTarget(t *testing.T) {
	const source = `package sample
import sl "slices"
func run(values []string, target string) int {
	return sl.Index[[]string](values, target)
}`
	for _, test := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "default"},
		{name: "full_only", options: pipeline.ExtractOptions{EnabledStages: map[pipeline.StageID]bool{pipeline.StageFullValueFlow: true}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(test.options).Extract("aliased-generic.go", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeArgOf || result.EdgeTargetIdentity(edge).Name != "Index" {
					continue
				}
				if target := result.EdgeTargetIdentity(edge); target.PkgName != "slices" {
					t.Fatalf("Index target package = %q, want slices; target=%#v", target.PkgName, target)
				}
				found++
			}
			if found != 2 {
				t.Fatalf("Index arg_of edges = %d, want 2", found)
			}
		})
	}
}

// TestGoCalleeReferenceClassification verifies import evidence is attached only to imported selectors.
func TestGoCalleeReferenceClassification(t *testing.T) {
	tests := []struct {
		name       string
		statement  string
		imports    map[string]string
		wantState  basetypes.ResolutionState
		wantSource basetypes.ResolutionEvidence
	}{
		{name: "identifier", statement: "run(value)", wantState: basetypes.ResolutionUnresolved},
		{name: "imported selector", statement: "fmt.Println(value)", imports: map[string]string{"fmt": "fmt"}, wantState: basetypes.ResolutionUnresolved, wantSource: basetypes.EvidenceExplicitImport},
		{name: "local selector", statement: "client.Do(value)", wantState: basetypes.ResolutionUnresolved},
		{name: "function literal", statement: "func() {}()", wantState: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call, src := callExprInFunc(t, tt.statement)
			walker := &goFlowWalker{src: src, imports: tt.imports}
			got := walker.calleeRefClassification(call)
			if got.State != tt.wantState || got.Evidence != tt.wantSource {
				t.Fatalf("classification = %#v, want state=%v evidence=%v", got, tt.wantState, tt.wantSource)
			}
		})
	}
}

// TestGoCalleeRefPreservesCallableIdentity verifies direct, method, and generic call targets.
func TestGoCalleeRefPreservesCallableIdentity(t *testing.T) {
	tests := []struct {
		name, statement, wantName, wantPackage string
		wantKind                               basetypes.NodeKind
		imports                                map[string]string
	}{
		{name: "identifier", statement: "run(value)", wantName: "run", wantKind: basetypes.KindFunction},
		{name: "generic local", statement: "run[string](value)", wantName: "run", wantKind: basetypes.KindFunction},
		{name: "parenthesized function", statement: "(run)(value)", wantName: "run", wantKind: basetypes.KindFunction},
		{name: "parenthesized generic", statement: "(run[string, int])(value, other)", wantName: "run", wantKind: basetypes.KindFunction},
		{name: "parenthesized imported generic", statement: "(pkg.Run[string, int])(value, other)", wantName: "Run", wantPackage: "example.com/pkg", wantKind: basetypes.KindFunction, imports: map[string]string{"pkg": "example.com/pkg"}},
		{name: "method", statement: "client.Do(value)", wantName: "Do", wantKind: basetypes.KindMethod},
		{name: "imported selector", statement: "fmt.Println(value)", wantName: "Println", wantPackage: "fmt", wantKind: basetypes.KindFunction, imports: map[string]string{"fmt": "fmt"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call, src := exprInFunc(t, tt.statement)
			result := &basetypes.ExtractionResult{}
			em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "callee.go", FileID: "file", Language: basetypes.LanguageGo, Result: result})
			walker := &goFlowWalker{src: src, imports: tt.imports, em: em, filePath: "callee.go", topLevelFuncs: map[string]struct{}{"run": {}}}
			got := walker.calleeRef(call)
			if got.NodeKind != tt.wantKind || got.Name != tt.wantName || got.PkgName != tt.wantPackage {
				t.Fatalf("callee = %#v, want kind=%q name=%q package=%q; AST=%s", got, tt.wantKind, tt.wantName, tt.wantPackage, call.String())
			}
		})
	}
}

// TestGoFunctionLiteralCallDoesNotCreateUnnamedArgumentTarget verifies actual closure targets are source anchored.
func TestGoFunctionLiteralCallDoesNotCreateUnnamedArgumentTarget(t *testing.T) {
	const source = `package sample
func run(input string) { func(value string) {}(input) }`
	for _, test := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{name: "default"},
		{name: "full_only", options: pipeline.FullValueFlowOptions()},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewGoExtractorWithOptions(test.options).Extract("anonymous.go", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeArgOf {
					target := result.EdgeTargetIdentity(edge)
					if target.NodeKind != basetypes.KindClosure || target.Name == "" || target.StartLine != 2 || target.StartCol != 26 {
						t.Fatalf("invalid anonymous call argument target: %#v", edge)
					}
					found = true
				}
			}
			if !found {
				t.Fatal("missing actual closure argument binding")
			}
		})
	}
}

// TestGoGenericFunctionCallRecognition keeps generic local calls distinct from conversions and imported forms.
func TestGoGenericFunctionCallRecognition(t *testing.T) {
	tests := []struct {
		name, expr string
		topLevel   map[string]struct{}
		want       bool
	}{
		{name: "local generic", expr: "generic[string](v)", topLevel: map[string]struct{}{"generic": {}}, want: true},
		{name: "type conversion", expr: "string(v)", topLevel: map[string]struct{}{"string": {}}, want: false},
		{name: "qualified generic", expr: "slices.Index[[]string]([]string{v}, v)", topLevel: map[string]struct{}{"Index": {}}, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			node, src := exprInFunc(t, test.expr)
			walker := &goFlowWalker{src: src, topLevelFuncs: test.topLevel}
			if got := walker.isGenericFunctionCall(node); got != test.want {
				t.Fatalf("isGenericFunctionCall(%s) = %t, want %t", node.Type(), got, test.want)
			}
		})
	}
}
