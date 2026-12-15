package golang

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoForwardedReturnFieldsPreserveCallerArguments checks composition without joining call sites.
func TestGoForwardedReturnFieldsPreserveCallerArguments(t *testing.T) {
	const source = `package sample
type Item struct{ F string }
func sink(string) {}
func makeN(p string) Item { return Item{F:p} }
func wrap(p string) Item { return makeN(p) }
func outer(p string) Item { return wrap(p) }
func run(
 first string,
 second string,
) {
 a := outer(first); b := outer(second)
 sink(a.F)
 sink(b.F)
 a.F = second
 sink(a.F)
}`
	for _, full := range []bool{false, true} {
		result := extractLexicalFlow(t, source, full)
		for _, test := range []struct {
			read, source int
			candidate    bool
		}{{12, 8, true}, {13, 9, true}, {15, 14, false}} {
			want := []goReadValueSource{{line: test.source, candidate: test.candidate}}
			if got := goReadValueSourcesAt(result, test.read); !reflect.DeepEqual(got, want) {
				t.Errorf("full=%v line=%d got=%+v want=%+v", full, test.read, got, want)
			}
		}
	}
}

// TestGoForwardedReturnSlotsAndRejections checks tuple mapping and conservative unsupported returns.
func TestGoForwardedReturnSlotsAndRejections(t *testing.T) {
	for _, test := range []struct {
		name, declarations, call string
		want                     bool
	}{
		{"direct", `func wrap(p string) Item { return makeN(p) }`, "wrap(input)", true},
		{"branch", `func wrap(p string) Item { if len(p)>0 { return makeN(p) }; return makeN(p) }`, "wrap(input)", true},
		{"modified wrapper", `func wrap(p string) Item { p="safe"; return makeN(p) }`, "wrap(input)", false},
		{"modified callee", `func bad(p string) Item { p="safe"; return Item{F:p} }; func wrap(p string) Item { return bad(p) }`, "wrap(input)", false},
		{"address exposed", `func touch(*string) {}; func wrap(p string) Item { touch(&p); return makeN(p) }`, "wrap(input)", false},
		{"address alias write", `func wrap(p string) Item { alias:=&p; *alias="safe"; return makeN(p) }`, "wrap(input)", false},
		{"captured write", `func wrap(p string) Item { change:=func(){p="safe"}; change(); return makeN(p) }`, "wrap(input)", false},
		{"deferred write", `func wrap(p string) Item { defer func(){p="safe"}(); return makeN(p) }`, "wrap(input)", false},
		{"unrelated shadow", `func wrap(p string) Item { if true {p:="safe"; _=p}; return makeN(p) }`, "wrap(input)", true},
		{"branch overwrite", `func wrap(p string) Item { if len(p)>0 {p="safe"}; return makeN(p) }`, "wrap(input)", false},
		{"mixed independent return", `func wrap(p string) Item { if len(p)>0 {return makeN(p)}; return Item{F:"safe"} }`, "wrap(input)", true},
		{"recursive", `func wrap(p string) Item { return wrap(p) }`, "wrap(input)", false},
		{"mutual recursive", `func wrap(p string) Item { return other(p) }; func other(p string) Item { return wrap(p) }`, "wrap(input)", false},
		{"shadowed target", `func wrap(p string) Item { makeN:=func(string) Item{return Item{F:"safe"}}; return makeN(p) }`, "wrap(input)", false},
		{"external", `func wrap(p string) Item { return external(p) }`, "wrap(input)", false},
		{"unknown branch", `func wrap(p string) Item { if len(p)>0 { return makeN(p) }; return external(p) }`, "wrap(input)", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := "package sample\ntype Item struct{ F string }\nfunc sink(string) {}\nfunc makeN(p string) Item { return Item{F:p} }\n" + test.declarations + "\nfunc run(\ninput string,\n) {\nx := " + test.call + "\nsink(x.F)\n}"
			for _, full := range []bool{false, true} {
				got := goReadValueSourcesAt(extractLexicalFlow(t, source, full), 10)
				if hasGoReadSourceLine(got, 7) != test.want {
					t.Errorf("full=%v sources=%+v want input=%v", full, got, test.want)
				}
			}
		})
	}
	const tuple = `package sample
type Item struct{ F string }
func sink(string) {}
func pair(a,b string) (Item,Item) { return Item{F:a},Item{F:b} }
func wrap(a,b string) (Item,Item) { return pair(b,a) }
func explicit(a,b string) (string,Item) { return "", wrapOne(b) }
func wrapOne(p string) Item { return Item{F:p} }
func run(
first string,
second string,
) {
a,b := wrap(first,second)
sink(a.F)
sink(b.F)
_,c := explicit(first,second)
sink(c.F)
}`
	for _, full := range []bool{false, true} {
		r := extractLexicalFlow(t, tuple, full)
		for _, test := range []struct{ read, source int }{{13, 10}, {14, 9}, {16, 10}} {
			want := []goReadValueSource{{line: test.source, candidate: true}}
			if got := goReadValueSourcesAt(r, test.read); !reflect.DeepEqual(got, want) {
				t.Errorf("full=%v read=%d got=%+v want=%+v", full, test.read, got, want)
			}
		}
	}
}

// TestGoForwardedReturnBudgetKeepsPartialEvidence bounds expansion without inventing field definitions.
func TestGoForwardedReturnBudgetKeepsPartialEvidence(t *testing.T) {
	var source strings.Builder
	source.WriteString("package sample\ntype Item struct{ F string }\n")
	for i := 0; i < goReturnSummaryDepthLimit+1; i++ {
		fmt.Fprintf(&source, "func f%d(p string) Item { return f%d(p) }\n", i, i+1)
	}
	fmt.Fprintf(&source, "func f%d(p string) Item { return Item{F:p} }\n", goReturnSummaryDepthLimit+1)
	source.WriteString("func run(input string) { x:=f0(input); _=x.F }")
	for _, full := range []bool{false, true} {
		r := extractLexicalFlow(t, source.String(), full)
		found := false
		for _, diagnostic := range r.Quality.Diagnostics {
			if diagnostic.Code == basetypes.GapValueBindingBudget {
				found = true
			}
		}
		if !found || !r.Quality.Truncated {
			t.Errorf("full=%v missing summary budget diagnostic", full)
		}
	}
}

// TestGoForwardedReturnWorkBudgetBoundsBranchExpansion covers a shallow but broad forwarding graph.
func TestGoForwardedReturnWorkBudgetBoundsBranchExpansion(t *testing.T) {
	var source strings.Builder
	source.WriteString("package sample\ntype Item struct{ F string }\nfunc leaf(p string) Item {return Item{F:p}}\nfunc wrap(p string) Item {\n")
	for i := 0; i < goReturnSummaryWorkLimit; i++ {
		fmt.Fprintf(&source, "if len(p)==%d {return leaf(p)}\n", i)
	}
	source.WriteString("return leaf(p)\n}\nfunc run(p string) {x:=wrap(p); _=x.F}")
	for _, full := range []bool{false, true} {
		result := extractLexicalFlow(t, source.String(), full)
		if !result.Quality.Truncated {
			t.Errorf("full=%v summary expansion did not report its work limit", full)
		}
	}
}
