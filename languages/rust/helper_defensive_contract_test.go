package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustHelperDefensiveContracts verifies malformed and alias type inputs remain conservative.
func TestRustHelperDefensiveContracts(t *testing.T) {
	for _, test := range []struct {
		raw      string
		wantBase string
		wantArgs int
	}{
		{"", "", 0},
		{"Record", "Record", 0},
		{"Result<>", "Result", 0},
		{"Result<Vec<Item>, Option<Error>>", "Result", 2},
	} {
		t.Run(test.raw, func(t *testing.T) {
			base, args := splitRustGeneric(test.raw)
			if base != test.wantBase || len(args) != test.wantArgs {
				t.Fatalf("base=%q args=%v", base, args)
			}
		})
	}
	for _, test := range []struct {
		path, receiver, method string
	}{
		{"crate::api::Client::send", "crate::api::Client", "send"},
		{"send", "", "send"},
		{"crate::", "", ""},
		{"", "", ""},
	} {
		t.Run(test.path, func(t *testing.T) {
			receiver, method := splitRustPathReceiverAndMethod(test.path)
			if receiver != test.receiver || method != test.method {
				t.Fatalf("receiver=%q method=%q", receiver, method)
			}
		})
	}
	aliases := rustAliasMap{"api": "crate::service", "User": "crate::model::User"}
	if got := resolveRustTypeAlias("api::Client", aliases); got != "crate::service::Client" {
		t.Fatalf("qualified alias=%q", got)
	}
	if got := resolveRustTypeAlias("User", aliases); got != "crate::model::User" {
		t.Fatalf("direct alias=%q", got)
	}
	if got := resolveRustTypeAlias("Unknown", aliases); got != "Unknown" {
		t.Fatalf("unknown alias=%q", got)
	}
	if got := findEnclosingRustFunc(nil, 1); got != "" {
		t.Fatalf("nil range owner=%q", got)
	}
	if key, ok := rustDynamicSymbolKey(`get::<fn()>(b"native_run")`); !ok || key != "native_run" {
		t.Fatalf("dynamic symbol key=%q ok=%t", key, ok)
	}
	if _, ok := rustDynamicSymbolKey("plain_call()"); ok {
		t.Fatal("plain call classified as dynamic symbol")
	}
	for _, name := range []string{"fp_run", "callback", "worker_fn"} {
		if !rustFunctionPointerName(name) {
			t.Fatalf("function pointer name=%q", name)
		}
	}
	if rustFunctionPointerName("run") {
		t.Fatal("ordinary function classified as pointer")
	}
	if got := rustImportModulePath("crate::api::Client", "Client"); got != "crate::api" {
		t.Fatalf("import module=%q", got)
	}
	if got := rustImportModulePath("crate::api", "Client"); got != "crate::api" {
		t.Fatalf("unchanged import module=%q", got)
	}
	if mechanism, key, ok := rustDynamicCall(rustDeferredCall{isDynamic: true, dynamicKey: "native_run"}, nil); !ok || mechanism != basetypes.DynamicMechanismSymbolLookup || key != "native_run" {
		t.Fatalf("dynamic call mechanism=%q key=%q ok=%t", mechanism, key, ok)
	}
	if _, _, ok := rustDynamicCall(rustDeferredCall{}, nil); ok {
		t.Fatal("empty call classified as dynamic")
	}
	if visibility, scope, root := rustVisibilityFacts(nil, nil); visibility != basetypes.VisibilityPrivate || scope != "" || root != "" {
		t.Fatalf("nil visibility=%q/%q/%q", visibility, scope, root)
	}
	if got := rustModulePath("api::v1::client"); got != "api/v1/client" {
		t.Fatalf("module path=%q", got)
	}
}
