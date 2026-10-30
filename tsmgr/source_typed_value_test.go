package tsmgr

import (
	"strings"
	"testing"
)

// TestTypeScriptErasedValues unwraps erased type syntax without treating executable combinations as their operands.
func TestTypeScriptErasedValues(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"as call", "const result=(factory() as string);", "factory()"},
		{"assertion call", "const result=<string>factory();", "factory()"},
		{"non-null call", "const result=factory()!;", "factory()"},
		{"satisfies call", "const result=factory() satisfies string;", "factory()"},
		{"combined call", "const result=(factory()+other) as string;", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			var calls []string
			for _, operation := range sourceBindingFacts(t, ".ts", test.source) {
				for _, value := range operation.Results {
					calls = append(calls, value.Call.Text)
				}
			}
			if strings.Join(calls, "\n") != test.want {
				t.Fatalf("receiving calls=%v, want %s", calls, test.want)
			}
		})
	}
	for _, test := range []struct{ name, source, want string }{
		{"argument", "target((value as string));", "value"},
		{"fixed spread", "target(...([value] as const));", "value"},
		{"unknown spread", "target(...(values as string[]));", ""},
		{"combined argument", "target((value+other) as string);", "value+other"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var arguments []string
			for _, operation := range sourceBindingFacts(t, ".ts", test.source) {
				if operation.Text != test.source[:len(test.source)-1] {
					continue
				}
				for _, call := range operation.Calls {
					for _, argument := range call.Arguments {
						if !argument.Expanded {
							arguments = append(arguments, argument.Expression.Text)
						}
					}
				}
			}
			if strings.Join(arguments, "\n") != test.want {
				t.Fatalf("actual values=%v, want %s", arguments, test.want)
			}
		})
	}
}
