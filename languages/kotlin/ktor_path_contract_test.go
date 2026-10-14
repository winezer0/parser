package kotlin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestKotlinKtorInterpolatedPathStaysUnconfirmed checks route path evidence.
func TestKotlinKtorInterpolatedPathStaysUnconfirmed(t *testing.T) {
	const source = `import io.ktor.routing.*
fun Application.module(id: String) {
    get("/users") {}
    get("/users/$id") {}
}`
	result, err := NewKotlinExtractor().Extract("App.kt", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var routes int
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkKtor {
			continue
		}
		if node.Meta[basetypes.MetaContractID] != "http::GET::/users" {
			t.Fatalf("unconfirmed route became contract: %#v", node.Meta)
		}
		routes++
	}
	if routes != 1 {
		t.Fatalf("routes = %d, want 1", routes)
	}
}
