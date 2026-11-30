package golang

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
	"github.com/winezer0/parser/tsemitter"
)

// TestGoStructuralSelectorsUseShadowedDeclaration keeps receiver evidence aligned with the actual storage.
func TestGoStructuralSelectorsUseShadowedDeclaration(t *testing.T) {
	const source = `package sample
type A struct{ Value int }
type B struct{ Value int }
func run(x A) {
 {
 x := B{}
 x.Value = 1
 _ = x.Value
 }
 _ = x.Value
}`
	result := extractLexicalFlow(t, source, false)
	var facts []string
	for _, edge := range result.Edges {
		if (edge.Kind == basetypes.EdgeReads || edge.Kind == basetypes.EdgeWrites) && basetypes.ToNodeFromID(edge.To).Name == "Value" {
			facts = append(facts, fmt.Sprintf("%s|%s|%d", edge.Kind, edge.Meta[basetypes.MetaReceiverType], edge.Line))
		}
	}
	sort.Strings(facts)
	if got := strings.Join(facts, ","); got != "reads|A|10,reads|B|8,writes|B|7" {
		t.Fatalf("receiver facts=%s", got)
	}
}

// TestGoFlowShadowRestoresOuterBinding isolates lexical storage from same-name inner values.
func TestGoFlowShadowRestoresOuterBinding(t *testing.T) {
	for _, body := range []string{
		`{ x := "inner"; sink(x) }`,
		`if x := "inner"; flag { sink(x) }`,
		`for x := 0; x < 1; x++ { sink(x) }`,
		`for _, x := range []string{"inner"} { sink(x) }`,
		`switch x := "inner"; x { case "inner": sink(x) }`,
		`{ var x string; sink(x) }`,
		`{ var y, x = "first", "inner"; sink(x); _ = y }`,
	} {
		t.Run(body, func(t *testing.T) {
			for _, full := range []bool{false, true} {
				source := "package sample\nfunc sink(any) {}\nfunc run(x string, flag bool) {\n" + body + "\nsink(x)\n}"
				result := extractLexicalFlow(t, source, full)
				var sources []string
				for _, edge := range result.Edges {
					if edge.Kind == basetypes.EdgeArgOf && edge.Line == 5 && basetypes.ToNodeFromID(edge.To).Name == "sink" {
						sources = append(sources, edge.From)
					}
				}
				if len(sources) != 1 {
					t.Fatalf("full=%t outer sink sources=%v", full, sources)
				}
				node := result.NodeByID(sources[0])
				if node == nil || node.Kind != basetypes.KindParam || node.Name != "x" || node.StartLine != 3 {
					t.Fatalf("full=%t outer sink bound to shadow: %+v", full, node)
				}
			}
		})
	}
}

// TestGoCaptureWithoutLexicalFactsPreservesConservativeFallback verifies extraction without a complete name snapshot.
func TestGoCaptureWithoutLexicalFactsPreservesConservativeFallback(t *testing.T) {
	literal, source := exprInFunc(t, `func(p string) (named string) {
 var declared string
 const label = "value"
 local := p
 for index, value := range []string{local} { _, _ = index, value }
 for counter := 0; counter < 1; counter++ { _ = counter }
 _ = func() { _ = nestedOnly }
 fmt.Println(p)
 _, _, _, _ = declared, label, named, outer
 return
}`)
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{FilePath: "fallback.go", Language: basetypes.LanguageGo, Result: result})
	owner := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindClosure, Name: "literal", OwnedByCurrentModule: true})
	result.AddNode(owner)
	emitGoClosureLocals(owner.ID, literal, source, em)
	NewGoHandler().emitGoClosureCaptures(owner.ID, literal, source, em, map[string]string{"fmt": "fmt"})
	var captures []string
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures {
			captures = append(captures, basetypes.ToNodeFromID(edge.To).Name)
		}
	}
	// Without lexical evidence, an import spelling may still be shadowed; preserve its unresolved boundary.
	if len(captures) != 2 || captures[0] != "fmt" || captures[1] != "outer" {
		t.Fatalf("fallback captures=%v, want fmt and outer", captures)
	}
}

// TestGoParallelAssignmentUsesOriginalValues prevents earlier LHS writes from changing later RHS reads.
func TestGoParallelAssignmentUsesOriginalValues(t *testing.T) {
	const source = `package sample
func sink(string) {}
func run(x string) {
 x, y := "clean", x
 sink(y)
}`
	for _, full := range []bool{false, true} {
		result := extractLexicalFlow(t, source, full)
		parameter := goFixtureNode(t, result, basetypes.KindParam, "x")
		local := goFixtureNode(t, result, basetypes.KindLocal, "y")
		requireGoFixtureEdge(t, result, parameter.ID, local.ID, basetypes.EdgeValueFlow)
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeValueFlow && edge.To == local.ID && edge.From != parameter.ID {
				t.Fatalf("full=%t RHS saw new x: %+v", full, edge)
			}
		}
	}
}

// TestGoCallAssignmentReadsInputsBeforeResults prevents a reused short declaration from feeding its own result into the call.
func TestGoCallAssignmentReadsInputsBeforeResults(t *testing.T) {
	const source = `package sample
func pair(value string) (string, error) { return value, nil }
func run(x string) {
 x, err := pair(x)
 _ = x
 _ = err
}`
	for _, full := range []bool{false, true} {
		result := extractLexicalFlow(t, source, full)
		parameter := goFixtureNode(t, result, basetypes.KindParam, "x")
		found := false
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeArgOf && edge.Line == 4 {
				if edge.From != parameter.ID {
					t.Fatalf("full=%t call argument read its own result: %+v", full, edge)
				}
				found = true
			}
		}
		if !found {
			t.Fatalf("full=%t missing pair input", full)
		}
	}
}

// TestGoConditionalVersionsStayCandidates joins values only within the same declaration.
func TestGoConditionalVersionsStayCandidates(t *testing.T) {
	const source = `package sample
func sink(string) {}
func run(x string, flag bool) string {
 if flag { x = "changed" }
 sink(x)
 return x
}`
	for _, full := range []bool{false, true} {
		result := extractLexicalFlow(t, source, full)
		kinds := map[basetypes.NodeKind]bool{}
		returns := 0
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeArgOf && edge.Line == 5 {
				if edge.Meta[basetypes.MetaCandidate] != true {
					t.Fatalf("full=%t joined value became certain: %+v", full, edge)
				}
				kinds[basetypes.ToNodeFromID(edge.From).NodeKind] = true
			}
			if edge.Kind == basetypes.EdgeValueFlow && edge.Line == 6 {
				if edge.Meta[basetypes.MetaCandidate] != true {
					t.Fatalf("full=%t joined return became certain: %+v", full, edge)
				}
				returns++
			}
		}
		if len(kinds) != 2 || !kinds[basetypes.KindParam] || !kinds[basetypes.KindLocal] {
			t.Fatalf("full=%t missing conditional alternatives: %v", full, kinds)
		}
		if returns != 2 {
			t.Fatalf("full=%t return alternatives=%d", full, returns)
		}
	}
}

// TestGoImportShadowKeepsFieldValues prevents an import alias from suppressing local object reads.
func TestGoImportShadowKeepsFieldValues(t *testing.T) {
	const source = `package sample
import "time"
type Record struct { Value string }
func sink(string) {}
func run(input string) {
 _ = time.Second
 { time := Record{Value: input}; sink(time.Value) }
 _ = time.Second
}`
	for _, full := range []bool{false, true} {
		result := extractLexicalFlow(t, source, full)
		found := false
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeArgOf || edge.Line != 7 {
				continue
			}
			read := result.NodeByID(edge.From)
			if read == nil || read.Meta[basetypes.MetaValueAccess] != basetypes.ValueAccessRead || read.Meta[basetypes.MetaFieldPath] != "Value" {
				t.Fatalf("full=%t imported alias replaced local field read: %+v", full, edge)
			}
			found = true
		}
		if !found {
			t.Fatalf("full=%t missing local field argument", full)
		}
	}
}

// TestGoCaptureBindingKinds distinguishes outer storage from named functions and builtin spellings.
func TestGoCaptureBindingKinds(t *testing.T) {
	const source = `package sample
func sink(string) {}
func named() {}
func outer(len string) {
 shared := len
 _ = func() { sink(shared); sink(len); _ = named }
}`
	result := extractLexicalFlow(t, source, false)
	targets := map[string]string{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures {
			targets[basetypes.ToNodeFromID(edge.To).Name] = edge.To
		}
	}
	if len(targets) != 2 || targets["shared"] == "" || targets["len"] == "" {
		t.Fatalf("capture targets=%v", targets)
	}
	if node := result.NodeByID(targets["shared"]); node == nil || node.Kind != basetypes.KindLocal || node.StartLine != 5 {
		t.Fatalf("wrong local capture: %+v", node)
	}
	if node := result.NodeByID(targets["len"]); node == nil || node.Kind != basetypes.KindParam || node.StartLine != 4 {
		t.Fatalf("wrong parameter capture: %+v", node)
	}
}

// TestGoCaptureBeforeInnerShadow selects the actual outer declaration at each reference.
func TestGoCaptureBeforeInnerShadow(t *testing.T) {
	const source = `package sample
func sink(string) {}
func outer(x string) {
 _ = func() { sink(x); { x := "local"; sink(x) } }
}`
	result := extractLexicalFlow(t, source, false)
	var targets []string
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCaptures && basetypes.ToNodeFromID(edge.To).Name == "x" {
			targets = append(targets, edge.To)
		}
	}
	if len(targets) != 1 {
		t.Fatalf("capture targets=%v", targets)
	}
	node := result.NodeByID(targets[0])
	if node == nil || node.Kind != basetypes.KindParam || node.StartLine != 3 {
		t.Fatalf("capture selected inner shadow: %+v", node)
	}
}

// TestGoCapturedGlobalDoesNotBindUnrelatedLocal rejects name-only fallback outside lexical scope.
func TestGoCapturedGlobalDoesNotBindUnrelatedLocal(t *testing.T) {
	const source = `package sample
var shared string
func other() { shared := "unrelated"; _ = shared }
func run() { _ = func() { _ = shared } }`
	result := extractLexicalFlow(t, source, false)
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCaptures || basetypes.ToNodeFromID(edge.To).Name != "shared" {
			continue
		}
		if node := result.NodeByID(edge.To); node != nil && node.Kind == basetypes.KindLocal {
			t.Fatalf("global capture selected unrelated local: %+v", node)
		}
		return
	}
	t.Fatal("missing external-variable capture")
}

// extractLexicalFlow exercises independent base and full stages on inline source.
func extractLexicalFlow(t *testing.T, source string, full bool) *basetypes.ExtractionResult {
	t.Helper()
	extractor := NewGoExtractor()
	if full {
		options := pipeline.FullValueFlowOptions()
		options.DisabledStages = map[pipeline.StageID]bool{pipeline.StageBaseValueFlow: true}
		extractor = NewGoExtractorWithOptions(options)
	}
	result, err := extractor.Extract("lexical-flow.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Quality.OverallStatus == basetypes.StageStatusFailed {
		t.Fatalf("invalid extraction: %+v", result.Quality)
	}
	return result
}
