package tsmgr

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// TestPythonFixedSequenceArguments distinguishes literal slots from uncertain unpacking.
func TestPythonFixedSequenceArguments(t *testing.T) {
	for _, test := range []struct {
		name, arguments string
		want            []string
	}{
		{"tuple", "*(first, second), third", []string{"1::first:false", "2::second:false", "3::third:false"}},
		{"list", "*[first, second]", []string{"1::first:false", "2::second:false"}},
		{"empty", "*[], value", []string{"1::value:false"}},
		{"keyword", "second=value, *[first]", []string{"0:second:value:false", "1::first:false"}},
		{"unknown", "*values", []string{"1::*values:true"}},
		{"nested", "*[first, *values]", []string{"1::*[first, *values]:true"}},
		{"comprehension", "*[x for x in values]", []string{"1::*[x for x in values]:true"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := pythonSourceArgumentShapes(t, test.arguments)
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("arguments=%v want=%v", got, test.want)
			}
		})
	}
}

// pythonSourceArgumentShapes checks registered syntax identities before comparing effective argument slots.
func pythonSourceArgumentShapes(t *testing.T, arguments string) []string {
	t.Helper()
	source := "def run():\n    target(" + arguments + ")\n"
	var shapes []string
	for _, fact := range sourceBindingFacts(t, ".py", source) {
		if fact.Type != "call" || !strings.HasPrefix(fact.Text, "target(") {
			continue
		}
		for _, argument := range fact.Calls[0].Arguments {
			expression := argument.Expression
			if source[expression.StartByte:expression.EndByte] != expression.Text {
				t.Fatalf("argument source identity changed: %+v", argument)
			}
			shapes = append(shapes, fmt.Sprintf("%d:%s:%s:%t", argument.Position, argument.Name, expression.Text, argument.Expanded))
		}
	}
	return shapes
}
