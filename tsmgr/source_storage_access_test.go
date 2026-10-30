package tsmgr

import (
	"fmt"
	"strings"
	"testing"
)

// TestStorageWriteAndReadOccurrences separates storage targets, bases and later reads in each registered grammar.
func TestStorageWriteAndReadOccurrences(t *testing.T) {
	for _, test := range []struct{ name, extension, source, statement, expression, base, selector, kind string }{
		{"Go member", ".go", "package p\nfunc f(){obj.field=makeValue();sink(obj.field)}", "obj.field=makeValue()", "obj.field", "obj", "field", "member"},
		{"Go index", ".go", "package p\nfunc f(){items[0]=makeValue();sink(items[0])}", "items[0]=makeValue()", "items[0]", "items", "0", "index"},
		{"Go pointer", ".go", "package p\nfunc f(){*ptr=makeValue();sink(*ptr)}", "*ptr=makeValue()", "*ptr", "ptr", "", "dereference"},
		{"Python member", ".py", "obj.field=makeValue()\nsink(obj.field)\n", "obj.field=makeValue()", "obj.field", "obj", "field", "member"},
		{"Python destructured member", ".py", "a,obj.field=makeValue()\nsink(obj.field)\n", "a,obj.field=makeValue()", "obj.field", "obj", "field", "member"},
		{"JavaScript member", ".js", "obj.field=makeValue();sink(obj.field);", "obj.field=makeValue()", "obj.field", "obj", "field", "member"},
		{"JavaScript destructured member", ".js", "[a,obj.field]=makeValue();sink(obj.field);", "[a,obj.field]=makeValue()", "obj.field", "obj", "field", "member"},
		{"TypeScript index", ".ts", "items[0]=makeValue();sink(items[0]);", "items[0]=makeValue()", "items[0]", "items", "0", "index"},
		{"Java member", ".java", "class C{void f(){obj.field=makeValue();sink(obj.field);}}", "obj.field=makeValue()", "obj.field", "obj", "field", "member"},
		{"CSharp member", ".cs", "class C{void F(){obj.Field=makeValue();sink(obj.Field);}}", "obj.Field=makeValue()", "obj.Field", "obj", "Field", "member"},
		{"CSharp index", ".cs", "class C{void F(){items[0]=makeValue();sink(items[0]);}}", "items[0]=makeValue()", "items[0]", "items", "0", "index"},
		{"PHP member", ".php", "<?php $obj->field=makeValue();sink($obj->field);", "$obj->field=makeValue()", "$obj->field", "$obj", "field", "member"},
		{"Kotlin member", ".kt", "fun f(){obj.field=makeValue();sink(obj.field)}", "obj.field=makeValue()", "obj.field", "obj", "field", "member"},
		{"Kotlin index", ".kt", "fun f(){items[0]=makeValue();sink(items[0])}", "items[0]=makeValue()", "items[0]", "items", "0", "index"},
		{"Rust member", ".rs", "fn f(){obj.field=makeValue();sink(obj.field);}", "obj.field=makeValue()", "obj.field", "obj", "field", "member"},
		{"C pointer", ".c", "void f(){*ptr=makeValue();sink(*ptr);}", "*ptr=makeValue()", "*ptr", "ptr", "", "dereference"},
		{"C++ member", ".cpp", "void f(){obj.field=makeValue();sink(obj.field);}", "obj.field=makeValue()", "obj.field", "obj", "field", "member"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var writes, reads []string
			for _, operation := range sourceBindingFacts(t, test.extension, test.source) {
				for _, access := range operation.Accesses {
					if access.Expression.Text != test.expression {
						continue
					}
					identity := fmt.Sprintf("%s|%s|%s|%s", access.Kind, access.Expression.Text, access.Base.Text, access.Selector.Text)
					if operation.Text == test.statement && access.Written {
						writes = append(writes, identity)
					}
					if strings.Contains(operation.Text, "sink(") && !access.Written {
						reads = append(reads, identity)
					}
				}
			}
			want := strings.Join([]string{test.kind, test.expression, test.base, test.selector}, "|")
			if strings.Join(writes, "\n") != want || strings.Join(reads, "\n") != want {
				t.Fatalf("writes=%v reads=%v, want %s", writes, reads, want)
			}
		})
	}
}

// TestStorageSelectorsRetainDynamicShapes rejects partial static claims for compound selectors.
func TestStorageSelectorsRetainDynamicShapes(t *testing.T) {
	for _, test := range []struct{ extension, source, expression string }{
		{".py", "items[0, index]=makeValue()\n", "items[0, index]"},
		{".py", "items[index]=makeValue()\n", "items[index]"},
		{".ts", "items[index]=makeValue();", "items[index]"},
		{".cs", "class C{void F(){items[0,index]=makeValue();}}", "items[0,index]"},
	} {
		t.Run(test.extension+test.expression, func(t *testing.T) {
			found := false
			for _, operation := range sourceBindingFacts(t, test.extension, test.source) {
				for _, access := range operation.Accesses {
					if access.Expression.Text != test.expression {
						continue
					}
					found = true
					if access.StaticSelector {
						t.Fatalf("dynamic selector acquired a static claim: %+v", access)
					}
				}
			}
			if !found {
				t.Fatal("storage occurrence missing")
			}
		})
	}
}
