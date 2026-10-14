package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJSRequireDestructuringPreservesNamedBindings checks CommonJS object patterns.
func TestJSRequireDestructuringPreservesNamedBindings(t *testing.T) {
	source := []byte("const { readFile: read, writeFile } = require('fs');\nread();\nwriteFile();\n")
	result, err := NewJavaScriptExtractor().Extract("require_named.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"read": "readFile", "writeFile": "writeFile"}
	seen := map[string]bool{}
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportPath != "fs" {
			continue
		}
		imported, ok := want[fact.LocalName]
		if !ok || fact.ImportedName != imported || fact.BindingKind != basetypes.ImportBindingKindNamed || fact.StartLine != 1 || fact.StartCol == 0 {
			t.Errorf("unexpected require binding: %+v", fact)
			continue
		}
		seen[fact.LocalName] = true
	}
	for local := range want {
		if !seen[local] {
			t.Errorf("missing require binding for %q: %+v", local, result.ImportBindingFacts)
		}
	}
}

// TestJSNestedRequireDoesNotBorrowOuterDeclarator keeps binding evidence local.
func TestJSNestedRequireDoesNotBorrowOuterDeclarator(t *testing.T) {
	result, err := NewJavaScriptExtractor().Extract("nested_require.js", []byte("const x = wrap(require('fs'));\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportPath == "fs" && fact.LocalName != "" {
			t.Errorf("nested require borrowed outer binding: %+v", fact)
		}
	}
}

// TestJSRequireDestructuringDefaultsPreserveNames checks defaulted CommonJS bindings.
func TestJSRequireDestructuringDefaultsPreserveNames(t *testing.T) {
	source := []byte("const { readFile = fallback, writeFile: writer = fallback2 } = require('fs');\n")
	result, err := NewJavaScriptExtractor().Extract("require_defaults.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"readFile": "readFile", "writer": "writeFile"}
	for _, fact := range result.ImportBindingFacts {
		if fact.ImportPath != "fs" {
			continue
		}
		if fact.BindingKind != basetypes.ImportBindingKindNamed || fact.ImportedName != want[fact.LocalName] {
			t.Errorf("unexpected require binding: %+v", fact)
			continue
		}
		delete(want, fact.LocalName)
	}
	if len(want) != 0 {
		t.Fatalf("missing defaulted bindings: %#v", want)
	}
}
