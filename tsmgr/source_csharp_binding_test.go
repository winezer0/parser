package tsmgr

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// TestCSharpArgumentWrappers preserves labels and prevents by-reference arguments from proving value propagation.
func TestCSharpArgumentWrappers(t *testing.T) {
	for _, test := range []struct {
		name, arguments string
		want            []string
	}{
		{"positional", "first, value", []string{"1::first:false", "2::value:false"}},
		{"named", "second: value, first: safe", []string{"0:second:value:false", "0:first:safe:false"}},
		{"mixed", "first: safe, value", []string{"0:first:safe:false", "2::value:false"}},
		{"ref", "ref value", []string{"1::value:true"}},
		{"out", "out value", []string{"1::value:true"}},
		{"in", "in value", []string{"1::value:true"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			facts := sourceBindingFacts(t, ".cs", "class C { void Run() { target("+test.arguments+"); } }")
			var got []string
			for _, fact := range facts {
				if fact.Type != "invocation_expression" || !strings.HasPrefix(fact.Text, "target(") {
					continue
				}
				for _, argument := range fact.Calls[0].Arguments {
					got = append(got, fmt.Sprintf("%d:%s:%s:%t", argument.Position, argument.Name, argument.Expression.Text, argument.Expanded))
				}
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("arguments=%v want=%v", got, test.want)
			}
		})
	}
}
