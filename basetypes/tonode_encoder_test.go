package basetypes

import (
	"net/url"
	"testing"
)

// TestFieldEncodingRoundTrip verifies that reserved bracket characters and percent signs survive ID parsing.
func TestFieldEncodingRoundTrip(t *testing.T) {
	tn := ToNode{
		NodeKind:    NodeKind("function[]%"),
		Name:        "name[]%25",
		FilePath:    "pkg/[file]%25.go",
		QualName:    "pkg.Type[Method]%",
		PkgName:     "example/[pkg]%",
		SystemLayer: SystemLayer("layer[]%"),
		ScopeID:     "scope[]%",
		TypeName:    "Type[]%",
		Method:      "Run[]%",
		ImportType:  "module[]%",
		Language:    "go[]%",
		Ecosys:      "gin[]%",
		Alias:       "alias[]%",
		Version:     "v[]%",
		IsResolved:  true,
	}

	id := tn.InitToNodeID()
	tn.ID = id
	if id != "NODE::[function%5B%5D%25]::[name%5B%5D%2525]::[pkg/%5Bfile%5D%2525.go]::[0]::[0]::[QualName:pkg.Type%5BMethod%5D%25]::[PkgName:example/%5Bpkg%5D%25]::[SystemLayer:layer%5B%5D%25]::[ScopeID:scope%5B%5D%25]::[TypeName:Type%5B%5D%25]::[Method:Run%5B%5D%25]::[ImportType:module%5B%5D%25]::[Language:go%5B%5D%25]::[Ecosys:gin%5B%5D%25]::[Alias:alias%5B%5D%25]::[Version:v%5B%5D%25]" {
		t.Fatalf("encoded ID = %q", id)
	}

	parsed := ToNodeFromID(id)
	if parsed != tn {
		t.Fatalf("decoded ToNode = %#v, want %#v", parsed, tn)
	}
}

// TestEncodeDecode verifies exact percent-encoding and malformed escape handling.
func TestEncodeDecode(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		encoded string
	}{
		{name: "empty", value: "", encoded: ""},
		{name: "reserved", value: "[]%", encoded: "%5B%5D%25"},
		{name: "literal escape", value: "%5B", encoded: "%255B"},
		{name: "ordinary URL characters", value: "pkg/a+b:c", encoded: "pkg/a+b:c"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			encoded := encodeField(tc.value)
			if encoded != tc.encoded {
				t.Fatalf("encode(%q) = %q, want %q", tc.value, encoded, tc.encoded)
			}
			decoded, err := url.PathUnescape(encoded)
			if err != nil {
				t.Fatalf("decode(%q) returned error: %v", encoded, err)
			}
			if decoded != tc.value {
				t.Fatalf("decode(%q) = %q, want %q", encoded, decoded, tc.value)
			}
		})
	}

	if _, err := url.PathUnescape("%"); err == nil {
		t.Fatal("decode malformed escape returned nil error")
	}
}
