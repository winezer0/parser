package tsmgr

import "testing"

// TestExplicitCallReceivers retains real receiver syntax without manufacturing implicit formal parameters.
func TestExplicitCallReceivers(t *testing.T) {
	for _, test := range []struct{ name, extension, source, call, receiver string }{
		{"Java", ".java", "class C { void f(){ obj.target(value); } }", "obj.target(value)", "obj"},
		{"CSharp", ".cs", "class C { void F(){ obj.Target(value); } }", "obj.Target(value)", "obj"},
		{"PHP", ".php", "<?php $obj->target($value);", "$obj->target($value)", "$obj"},
		{"Kotlin", ".kt", "fun f(){obj.target(value)}", "obj.target(value)", "obj"},
		{"C++", ".cpp", "void f(){ obj.target(value); }", "obj.target(value)", "obj"},
	} {
		t.Run(test.name, func(t *testing.T) {
			found := false
			for _, fact := range sourceBindingFacts(t, test.extension, test.source) {
				for _, call := range fact.Calls {
					if call.Call.Text != test.call {
						continue
					}
					found = true
					if call.Receiver.Text != test.receiver || len(call.Arguments) != 1 || call.Arguments[0].Position != 1 {
						t.Fatalf("receiver contaminated explicit argument slots: %+v", call)
					}
				}
			}
			if !found {
				t.Fatal("call occurrence unavailable")
			}
		})
	}
}
