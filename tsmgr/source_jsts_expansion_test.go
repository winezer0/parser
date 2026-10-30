package tsmgr

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// TestJSTSFixedSequenceArguments distinguishes literal array slots from holes and runtime iterables.
func TestJSTSFixedSequenceArguments(t *testing.T) {
	for _, extension := range []string{".js", ".ts"} {
		for _, test := range []struct {
			name, input string
			want        []string
		}{
			{"fixed", `...[first, value], third`, []string{"1:first:false", "2:value:false", "3:third:false"}},
			{"wrapped", `...(([first, value]))`, []string{"1:first:false", "2:value:false"}},
			{"empty", `...[], value`, []string{"1:value:false"}},
			{"trailing comma", `...[first, value,]`, []string{"1:first:false", "2:value:false"}},
			{"comment", `...[first, /* gap */ value]`, []string{"1:first:false", "2:value:false"}},
			{"hole", `...[, value]`, []string{"1:...[, value]:true"}},
			{"middle hole", `...[first,,value]`, []string{"1:...[first,,value]:true"}},
			{"only holes", `...[,,]`, []string{"1:...[,,]:true"}},
			{"nested spread", `...[first, ...values]`, []string{"1:...[first, ...values]:true"}},
			{"unknown", `...values`, []string{"1:...values:true"}},
			{"string iterable", `..."ab"`, []string{`1:..."ab":true`}},
		} {
			t.Run(extension+"/"+test.name, func(t *testing.T) {
				source := "function run() { target(" + test.input + "); }"
				got := fixedSequenceArgumentShapes(t, extension, source, "call_expression")
				if !reflect.DeepEqual(got, test.want) {
					t.Fatalf("arguments=%q want=%q", got, test.want)
				}
			})
		}
	}
}

// fixedSequenceArgumentShapes checks actual source bytes before comparing expanded slot identities.
func fixedSequenceArgumentShapes(t *testing.T, extension, source, kind string) []string {
	t.Helper()
	var got []string
	for _, fact := range sourceBindingFacts(t, extension, source) {
		if fact.Type != kind || !strings.HasPrefix(fact.Text, "target(") {
			continue
		}
		for _, argument := range fact.Calls[0].Arguments {
			if source[argument.Expression.StartByte:argument.Expression.EndByte] != argument.Expression.Text {
				t.Fatal("argument bytes changed")
			}
			got = append(got, fmt.Sprintf("%d:%s:%t", argument.Position, argument.Expression.Text, argument.Expanded))
		}
	}
	return got
}
