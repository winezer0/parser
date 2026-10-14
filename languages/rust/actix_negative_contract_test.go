package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustActixRoutesRequireStaticImportedAttributes rejects ambiguous route facts.
func TestRustActixRoutesRequireStaticImportedAttributes(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{
			name: "missing import",
			source: `#[get("/missing")]
fn handler() {}`,
		},
		{
			name: "unknown attribute",
			source: `use actix_web::get;
#[trace("/ignored")]
fn handler() {}`,
		},
		{
			name: "dynamic path",
			source: `use actix_web::get;
#[get(PATH)]
fn handler() {}`,
		},
		{
			name: "attribute without function",
			source: `use actix_web::get;
#[get("/orphan")]
struct Marker;`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewRustExtractor().Extract("actix_negative.rs", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkActix {
					t.Fatalf("unexpected Actix route: %+v", node)
				}
			}
		})
	}
}
