package golang

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoParentFieldOverwriteInvalidatesOnlyReplacedSubtrees checks strong and weak parent updates.
func TestGoParentFieldOverwriteInvalidatesOnlyReplacedSubtrees(t *testing.T) {
	const source = `package sample
type Nested struct{ F, G string }
type Box struct{ N Nested }
func sink(string) {}
func run(input string, flag bool) {
 var x Box
 x.N.F = input
 x.N.G = input
 x.N = Nested{}
 sink(x.N.F)
 sink(x.N.G)
 x.N.F = input
 if flag { x.N = Nested{} }
 sink(x.N.F)
}`
	for _, full := range []bool{false, true} {
		t.Run(map[bool]string{false: "base", true: "full"}[full], func(t *testing.T) {
			result := extractLexicalFlow(t, source, full)
			if got := goReadValueSourcesAt(result, 10); hasGoReadSourceLine(got, 7) {
				t.Fatalf("strong parent overwrite retained tainted child sources: %v", got)
			}
			if got := goReadValueSourcesAt(result, 11); hasGoReadSourceLine(got, 8) {
				t.Fatalf("strong parent overwrite retained sibling child sources: %v", got)
			}
			if got := goReadValueSourcesAt(result, 14); !reflect.DeepEqual(got, []goReadValueSource{{line: 12, candidate: true}}) {
				t.Fatalf("weak parent overwrite sources=%+v, want candidate line 12", got)
			}
		})
	}
}

// TestGoShallowStructCopyPreservesPointerAliasesAndValueIsolation checks pointer and value subtrees.
func TestGoShallowStructCopyPreservesPointerAliasesAndValueIsolation(t *testing.T) {
	const source = `package sample
type Nested struct{ F string }
type Box struct{ P *Nested; V Nested }
func sink(string) {}
func run(input, replacement string) {
 p := &Nested{}
 p.F = input
 x := Box{P: p}
 x.V.F = input
 y := x
 y.P.F = replacement
 y.V.F = replacement
 sink(x.P.F)
 sink(x.V.F)
 old := x.P
 q := &Nested{}
 q.F = input
 x.P = q
 sink(old.F)
 sink(x.P.F)
}`
	for _, full := range []bool{false, true} {
		t.Run(map[bool]string{false: "base", true: "full"}[full], func(t *testing.T) {
			result := extractLexicalFlow(t, source, full)
			cases := []struct {
				line int
				want []goReadValueSource
			}{
				{line: 13, want: []goReadValueSource{{line: 11}}},
				{line: 14, want: []goReadValueSource{{line: 9}}},
				{line: 19, want: []goReadValueSource{{line: 11}}},
				{line: 20, want: []goReadValueSource{{line: 17}}},
			}
			for _, test := range cases {
				if got := goReadValueSourcesAt(result, test.line); !reflect.DeepEqual(got, test.want) {
					t.Errorf("read at line %d sources=%+v, want %+v", test.line, got, test.want)
				}
			}
		})
	}
}

type goReadValueSource struct {
	line      int
	candidate bool
}

// goReadValueSourcesAt returns the exact value definitions reaching one source line's field read.
func goReadValueSourcesAt(result *basetypes.ExtractionResult, line int) []goReadValueSource {
	var sources []goReadValueSource
	for _, node := range result.Nodes {
		if node == nil || node.Name != goAccessValueName || node.StartLine != line || node.Meta[basetypes.MetaValueAccess] != basetypes.ValueAccessRead {
			continue
		}
		for _, edge := range result.Edges {
			if edge == nil || edge.Kind != basetypes.EdgeValueFlow || edge.To != node.ID {
				continue
			}
			from := result.NodeByID(edge.From)
			if from != nil {
				sources = append(sources, goReadValueSource{line: from.StartLine, candidate: edge.Meta[basetypes.MetaCandidate] == true})
			}
		}
	}
	return sources
}

// hasGoReadSourceLine reports whether a field read retains an exact prior write.
func hasGoReadSourceLine(sources []goReadValueSource, line int) bool {
	for _, source := range sources {
		if source.line == line {
			return true
		}
	}
	return false
}
