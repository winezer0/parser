package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSReExportBindingsIgnoreTrivia checks AST symbol identities through comments and whitespace.
func TestTSReExportBindingsIgnoreTrivia(t *testing.T) {
	src := []byte(`export { User /* alias note */ as Account, Profile as
  PublicProfile } from './users';`)
	result, err := NewTypeScriptExtractor().Extract("reexport-trivia.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, fact := range result.ImportBindingFacts {
		if fact.BindingKind != basetypes.ImportBindingKindReExport {
			continue
		}
		if fact.ImportPath != "./users" {
			t.Fatalf("unexpected re-export path: %#v", fact)
		}
		got[fact.ExportedName] = fact.ImportedName
	}
	if len(got) != 2 || got["Account"] != "User" || got["PublicProfile"] != "Profile" {
		t.Fatalf("re-export bindings=%v", got)
	}
}

// TestTSReExportBindingForms checks namespace, wildcard, type and quoted aliases.
func TestTSReExportBindingForms(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want map[string]string
	}{
		{"namespace", `export * as api from './api';`, map[string]string{"api": "*"}},
		{"wildcard", `export * from './api';`, map[string]string{"*": "*"}},
		{"wildcard comment", `export /* note */ * from './api';`, map[string]string{"*": "*"}},
		{"type", `export type { Profile as PublicProfile } from './api';`, map[string]string{"PublicProfile": "Profile"}},
		{"quoted", `export { Profile as 'public-profile' } from './api';`, map[string]string{"public-profile": "Profile"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewTypeScriptExtractor().Extract("reexport.ts", []byte(tc.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]string{}
			for _, fact := range result.ImportBindingFacts {
				if fact.BindingKind == basetypes.ImportBindingKindReExport {
					got[fact.ExportedName] = fact.ImportedName
				}
			}
			if len(got) != len(tc.want) {
				t.Fatalf("bindings=%v want=%v", got, tc.want)
			}
			for name, imported := range tc.want {
				if got[name] != imported {
					t.Fatalf("bindings=%v want=%v", got, tc.want)
				}
			}
		})
	}
}
