package tsmgr

import (
	"reflect"
	"testing"
)

// TestPHPFixedSequenceArguments expands only unkeyed array literals with exact element values.
func TestPHPFixedSequenceArguments(t *testing.T) {
	for _, test := range []struct {
		name, input string
		want        []string
	}{
		{"list", `...["safe", $value]`, []string{`1:"safe":false`, `2:$value:false`}},
		{"empty", `...[], $value`, []string{`1:$value:false`}},
		{"traditional array", `...array("safe", $value)`, []string{`1:"safe":false`, `2:$value:false`}},
		{"keyed", `...["second" => $value]`, []string{`1:...["second" => $value]:true`}},
		{"nested", `...["safe", ...$values]`, []string{`1:...["safe", ...$values]:true`}},
		{"unknown", `...$values`, []string{`1:...$values:true`}},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := "<?php function run() { target(" + test.input + "); }"
			got := fixedSequenceArgumentShapes(t, ".php", source, "function_call_expression")
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("arguments=%q want=%q", got, test.want)
			}
		})
	}
}
