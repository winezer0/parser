package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustAxumRouteRequiresExactImport checks framework import evidence.
func TestRustAxumRouteRequiresExactImport(t *testing.T) {
	for _, test := range []struct {
		name, source string
		wantRoute    bool
	}{
		{"fake package", `use fake_axum::Router; fn main() { Router::new().route("/fake", get(handler)); }`, false},
		{"real package", `use axum::Router; fn main() { Router::new().route("/real", axum::routing::get(handler)); }`, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewRustExtractor().Extract("axum_import.rs", []byte(test.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			seen := false
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkAxum {
					seen = true
				}
			}
			if seen != test.wantRoute {
				t.Errorf("Axum route=%v, want %v", seen, test.wantRoute)
			}
		})
	}
}
