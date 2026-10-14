package golang

import "testing"

// TestGoCatalogTypeIdentity preserves package evidence and rejects absent type names.
func TestGoCatalogTypeIdentity(t *testing.T) {
	for _, tc := range []struct {
		raw, pkg, name string
		ok             bool
	}{
		{"", "", "", false},
		{"*", "", "", false},
		{"*http.Request", "net/http", "Request", true},
		{"example.com/domain.Value", "example.com/domain", "Value", true},
		{"Local", "", "Local", true},
	} {
		t.Run(tc.raw, func(t *testing.T) {
			got, ok := parseGoDeclaredType(tc.raw, map[string]string{"http": "net/http"})
			if ok != tc.ok || got.packagePath != tc.pkg || got.name != tc.name {
				t.Fatalf("declared=(%#v,%t), want (%s,%s,%t)", got, ok, tc.pkg, tc.name, tc.ok)
			}
		})
	}
	for _, raw := range []string{"", "*"} {
		if got, ok := parseGoCatalogType(raw); ok || got != (goChainType{}) {
			t.Fatalf("empty catalog type=%#v,%t", got, ok)
		}
	}
	got, ok := parseGoCatalogType("*net/http.Request")
	if !ok || got.packagePath != "net/http" || got.name != "Request" {
		t.Fatalf("catalog=%#v,%t", got, ok)
	}
	got, ok = parseGoCatalogType("Response")
	if !ok || got.packagePath != "" || got.name != "Response" {
		t.Fatalf("unqualified catalog=%#v,%t", got, ok)
	}
}

// TestGoCatalogUnknownMethodResults does not invent returns for catalogued methods without return evidence.
func TestGoCatalogUnknownMethodResults(t *testing.T) {
	if got := catalogMethodReturnTypeAtPosition("github.com/redis/go-redis/v8", "Client", "Get", 0); got != "" {
		t.Fatalf("unknown redis result=%q", got)
	}
	if got := uniqueGoCatalogTypePackage(map[string]string{"bytes": "bytes", "bufio": "bufio"}, "Reader"); got != "" {
		t.Fatalf("ambiguous Reader package=%q", got)
	}
}
