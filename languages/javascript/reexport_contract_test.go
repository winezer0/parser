package javascript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestJSReExportAliasesKeepImportedAndExportedNames checks structured re-exports.
func TestJSReExportAliasesKeepImportedAndExportedNames(t *testing.T) {
	source := []byte("export { foo as bar, baz } from './a.js';\n" +
		"export * as ns from './b.js';\n" +
		"export * from './c.js';\n")
	result, err := NewJavaScriptExtractor().Extract("reexports.js", source, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"./a.js:bar": "foo", "./a.js:baz": "baz", "./b.js:ns": "*", "./c.js:*": "*"}
	for _, fact := range result.ImportBindingFacts {
		if fact.BindingKind != basetypes.ImportBindingKindReExport {
			continue
		}
		key := fact.ImportPath + ":" + fact.ExportedName
		if fact.ImportedName != want[key] || fact.StartLine <= 0 || fact.StartCol <= 0 {
			t.Errorf("re-export %s = %+v", key, fact)
		}
		delete(want, key)
	}
	if len(want) != 0 {
		t.Fatalf("missing re-export bindings: %#v", want)
	}
}
