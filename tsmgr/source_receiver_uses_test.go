package tsmgr

import "testing"

// TestInstanceReceiverUses requires a real receiver occurrence in its own instance callable.
func TestInstanceReceiverUses(t *testing.T) {
	for _, test := range []struct {
		name, extension, source, receiver string
		want                              bool
	}{
		{"Java instance", ".java", "class C{void f(){sink(this);}}", "this", true},
		{"Java static", ".java", "class C{static void f(){sink(this);}}", "this", false},
		{"Java lambda", ".java", "class C{void f(){Runnable r=()->sink(this);}}", "this", false},
		{"Java qualified outer", ".java", "class Outer{class Inner{void f(){sink(Outer.this);}}}", "this", false},
		{"CSharp instance", ".cs", "class C{void F(){Sink(this);}}", "this", true},
		{"CSharp static", ".cs", "class C{static void F(){Sink(this);}}", "this", false},
		{"PHP instance", ".php", "<?php class C{function f(){sink($this);}}", "$this", true},
		{"PHP static", ".php", "<?php class C{static function f(){sink($this);}}", "$this", false},
		{"PHP closure", ".php", "<?php class C{function f(){return function(){sink($this);};}}", "$this", false},
		{"Kotlin instance", ".kt", "class C {\nfun f(){sink(this)}\n}\n", "this", true},
		{"Kotlin extension", ".kt", "fun C.f(){sink(this)}", "this", true},
		{"Kotlin top level", ".kt", "fun f(){sink(this)}", "this", false},
		{"Kotlin labelled receiver", ".kt", "fun C.f(){sink(this@f)}", "this", false},
		{"C++ instance", ".cpp", "class C{void f(){sink(this);}};", "this", true},
		{"C++ static", ".cpp", "class C{static void f(){sink(this);}};", "this", false},
		{"C++ out of line", ".cpp", "void C::f(){sink(this);}", "this", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			found := false
			for _, operation := range sourceBindingFacts(t, test.extension, test.source) {
				for _, use := range operation.ReceiverUses {
					if use.Text != test.receiver {
						t.Fatalf("unexpected receiver: %+v", use)
					}
					found = true
				}
			}
			if found != test.want {
				t.Fatalf("instance receiver=%v want %v", found, test.want)
			}
		})
	}
}
