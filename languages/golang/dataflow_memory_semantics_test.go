package golang

import (
	"reflect"
	"sort"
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

func TestGoInlinePointerLiteralBindsAllocationAndPreservesOldAlias(t *testing.T) {
	const source = `package sample
type Nested struct{ F string }
type Box struct{ P *Nested }
func sink(string) {}
func run(first, second, third string, flag bool) {
 x := Box{P: &Nested{F: first}}
 sink(x.P.F)
 old := x.P
 x.P = &Nested{F: second}
 sink(x.P.F)
 sink(old.F)
 x.P = &Nested{F: third}
 sink(x.P.F)
 if flag { x.P = &Nested{F: second} }
 sink(x.P.F)
}`
	for _, full := range []bool{false, true} {
		t.Run(map[bool]string{false: "base", true: "full"}[full], func(t *testing.T) {
			result := extractLexicalFlow(t, source, full)
			for _, test := range []struct {
				line int
				want []goReadValueSource
			}{
				{line: 7, want: []goReadValueSource{{line: 6}}},
				{line: 10, want: []goReadValueSource{{line: 9}}},
				{line: 11, want: []goReadValueSource{{line: 6}}},
				{line: 13, want: []goReadValueSource{{line: 12}}},
				{line: 15, want: []goReadValueSource{{line: 12, candidate: true}, {line: 14, candidate: true}}},
			} {
				if got := goReadValueSourcesAt(result, test.line); !reflect.DeepEqual(got, test.want) {
					t.Errorf("read at line %d sources=%+v, want %+v", test.line, got, test.want)
				}
			}
		})
	}
}

func TestGoInlinePointerLiteralZeroInitializesOnlyProvenFields(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		wantSource  []goReadValueSource
		wantMissing bool
	}{
		{
			name: "known keyed struct",
			source: `package sample
type Nested struct{ F, G string }
func sink(string) {}
func run(input string) {
 value := &Nested{F: input}
 sink(value.G)
}`,
			wantSource: []goReadValueSource{{line: 5}},
		},
		{
			name: "unknown external type",
			source: `package sample
import "other"
func sink(string) {}
func run(input string) {
 value := &other.Nested{F: input}
 sink(value.G)
}`,
			wantMissing: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, full := range []bool{false, true} {
				t.Run(map[bool]string{false: "base", true: "full"}[full], func(t *testing.T) {
					result := extractLexicalFlow(t, test.source, full)
					if test.wantSource != nil {
						if got := goReadValueSourcesAt(result, 6); !reflect.DeepEqual(got, test.wantSource) {
							t.Fatalf("zero-field read sources=%+v, want %+v", got, test.wantSource)
						}
						foundZero := false
						for _, node := range result.Nodes {
							if node.Name == goZeroValueName && node.Meta[basetypes.MetaFieldPath] == "G" && node.Meta[basetypes.MetaValueZeroInitialized] == true {
								foundZero = true
							}
						}
						if !foundZero {
							t.Fatal("proven omitted field has no source-anchored zero definition")
						}
					}
					missing := false
					for _, diagnostic := range result.Quality.Diagnostics {
						missing = missing || diagnostic.Code == basetypes.GapValueDefinitionMissing
					}
					if missing != test.wantMissing {
						t.Fatalf("missing=%t, want %t: %+v", missing, test.wantMissing, result.Quality.Diagnostics)
					}
				})
			}
		})
	}
}

func TestGoRangePointerElementsPreserveCandidateFieldSources(t *testing.T) {
	for _, test := range []struct {
		name        string
		source      string
		readLine    int
		forbid      int
		allowOpaque bool
		want        []goReadValueSource
	}{
		{
			name:     "slice",
			readLine: 10,
			source: `package sample
type Item struct{ F string }
func sink(string) {}
func run(first, second string) {
	values := []*Item{
		&Item{F: first},
		&Item{F: second},
	}
	for _, item := range values {
		sink(item.F)
	}
	}`,
			want: []goReadValueSource{{line: 6, candidate: true}, {line: 7, candidate: true}},
		},
		{
			name:     "array",
			readLine: 10,
			source: `package sample
type Item struct{ F string }
func sink(string) {}
func run(first, second string) {
	values := [2]*Item{
		&Item{F: first},
		&Item{F: second},
	}
	for _, item := range values {
		sink(item.F)
	}
}`,
			want: []goReadValueSource{{line: 6, candidate: true}, {line: 7, candidate: true}},
		},
		{
			name:     "slice value copies",
			readLine: 10,
			source: `package sample
type Item struct{ F string }
func sink(string) {}
func run(first, second string) {
	values := []Item{
		Item{F: first},
		Item{F: second},
	}
	for _, item := range values {
		sink(item.F)
	}
}`,
			want: []goReadValueSource{{line: 6, candidate: true}, {line: 7, candidate: true}},
		},
		{
			name:     "map value",
			readLine: 10,
			source: `package sample
type Item struct{ F string }
func sink(string) {}
func run(first, second string) {
	values := map[string]*Item{
		"a": &Item{F: first},
		"b": &Item{F: second},
	}
	for _, item := range values {
		sink(item.F)
	}
}`,
			want: []goReadValueSource{{line: 6, candidate: true}, {line: 7, candidate: true}},
		},
		{
			name:     "map struct value copies",
			readLine: 10,
			source: `package sample
type Item struct{ F string }
func sink(string) {}
func run(first, second string) {
	values := map[string]Item{
		"a": Item{F: first},
		"b": Item{F: second},
	}
	for _, item := range values {
		sink(item.F)
	}
}`,
			want: []goReadValueSource{{line: 6, candidate: true}, {line: 7, candidate: true}},
		},
		{
			name:        "map single slot is key",
			readLine:    9,
			forbid:      6,
			allowOpaque: true,
			source: `package sample
type Item struct{ F string }
func sink(string) {}
func run(first string) {
	values := map[*Item]string{
		&Item{F: first}: "value",
	}
	for item := range values {
		sink(item.F)
	}
}`,
		},
		{
			name:     "channel",
			readLine: 9,
			source: `package sample
type Item struct{ F string }
func sink(string) {}
func run(first, second string) {
	values := make(chan *Item, 2)
	values <- &Item{F: first}
	values <- &Item{F: second}
	for item := range values {
		sink(item.F)
	}
}`,
			want: []goReadValueSource{{line: 6, candidate: true}, {line: 7, candidate: true}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, full := range []bool{false, true} {
				t.Run(map[bool]string{false: "base", true: "full"}[full], func(t *testing.T) {
					result := extractLexicalFlow(t, test.source, full)
					got := goReadValueSourcesAt(result, test.readLine)
					if test.forbid != 0 && hasGoReadSourceLine(got, test.forbid) {
						t.Fatalf("map key was incorrectly treated as an element value: %+v", got)
					}
					if test.allowOpaque {
						return
					}
					if !reflect.DeepEqual(got, test.want) {
						t.Fatalf("range element field sources=%+v, want %+v", got, test.want)
					}
				})
			}
		})
	}
}

func TestGoRangePointerElementWritesReachTheSharedAllocation(t *testing.T) {
	const source = `package sample
type Item struct{ F string }
func sink(string) {}
func run(first, replacement string) {
	values := []*Item{&Item{F: first}}
	for _, item := range values {
		item.F = replacement
		sink(item.F)
	}
	sink(values[0].F)
}`
	for _, full := range []bool{false, true} {
		t.Run(map[bool]string{false: "base", true: "full"}[full], func(t *testing.T) {
			result := extractLexicalFlow(t, source, full)
			want := []goReadValueSource{{line: 5, candidate: true}, {line: 7, candidate: true}}
			for _, line := range []int{8, 10} {
				if got := goReadValueSourcesAt(result, line); !reflect.DeepEqual(got, want) {
					t.Fatalf("shared pointer read at line %d=%+v, want %+v", line, got, want)
				}
			}
		})
	}
}

func TestGoCallResultCompositeFieldsReachExactCallsiteSlots(t *testing.T) {
	const source = `package sample
type Item struct{ F string }
func sink(string) {}
func makeN(input string) Item { return Item{F: input} }
func makePair(left, right string) (Item, Item) { return Item{F: left}, Item{F: right} }
func run(
	first string,
	second string,
) {
	value := makeN(first)
	sink(value.F)
	value.F = second
	sink(value.F)
	value = makeN(second)
	sink(value.F)
	left := makeN(first); right := makeN(second)
	sink(left.F)
	sink(right.F)
	pairLeft, pairRight := makePair(first, second)
	sink(pairLeft.F)
	sink(pairRight.F)
}`
	for _, full := range []bool{false, true} {
		t.Run(map[bool]string{false: "base", true: "full"}[full], func(t *testing.T) {
			result := extractLexicalFlow(t, source, full)
			for _, test := range []struct {
				readLine   int
				sourceLine int
			}{{11, 7}, {13, 12}, {15, 8}, {17, 7}, {18, 8}, {20, 7}, {21, 8}} {
				want := []goReadValueSource{{line: test.sourceLine, candidate: test.readLine != 13}}
				if got := goReadValueSourcesAt(result, test.readLine); !reflect.DeepEqual(got, want) {
					t.Errorf("call result read line %d sources=%+v, want %+v", test.readLine, got, want)
				}
			}
		})
	}
}

func TestGoCallResultFieldSummaryKeepsUnsupportedReturnsConservative(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		readLine  int
		inputLine int
	}{
		{
			name: "recursive return",
			source: `package sample
type Item struct{ F string }
func sink(string) {}
func makeN(input string, again bool) Item {
	if again { return makeN(input, false) }
	return Item{F: input}
}
func run(
	input string,
) {
	value := makeN(input, true)
	sink(value.F)
}`,
			readLine: 11, inputLine: 9,
		},
		{
			name: "callee body outside file",
			source: `package sample
type Item struct{ F string }
func sink(string) {}
func run(
	input string,
) {
	value := makeN(input)
	sink(value.F)
}`,
			readLine: 8, inputLine: 5,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, full := range []bool{false, true} {
				t.Run(map[bool]string{false: "base", true: "full"}[full], func(t *testing.T) {
					result := extractLexicalFlow(t, test.source, full)
					if got := goReadValueSourcesAt(result, test.readLine); hasGoReadSourceLine(got, test.inputLine) {
						t.Fatalf("unsupported return shape was treated as a proven field source: %+v", got)
					}
				})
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
	sort.Slice(sources, func(i, j int) bool {
		if sources[i].line != sources[j].line {
			return sources[i].line < sources[j].line
		}
		return !sources[i].candidate && sources[j].candidate
	})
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
