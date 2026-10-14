package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustAxumRoutesRejectUnsupportedStaticForms avoids fabricating route contracts.
func TestRustAxumRoutesRejectUnsupportedStaticForms(t *testing.T) {
	cases := []struct {
		name      string
		source    string
		wantRoute bool
	}{
		{
			name: "missing handler",
			source: `use axum::Router;
fn run() { Router::new().route("/missing"); }`,
		},
		{
			name: "dynamic path",
			source: `use axum::Router;
fn path() -> &'static str { "/dynamic" }
fn run() { Router::new().route(path(), axum::routing::get(run)); }`,
		},
		{
			name: "hashed raw string",
			source: `use axum::Router;
fn run() { Router::new().route(r##"/dynamic"##, axum::routing::get(run)); }`,
			wantRoute: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewRustExtractor().Extract("axum_boundary.rs", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			foundRoute := false
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkAxum {
					foundRoute = true
				}
			}
			if foundRoute != tc.wantRoute {
				t.Fatalf("route=%t, want %t", foundRoute, tc.wantRoute)
			}
		})
	}
}
