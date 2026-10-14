package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSTRPCComputedProcedureKeyStaysUnresolved checks procedure name evidence.
func TestTSTRPCComputedProcedureKeyStaysUnresolved(t *testing.T) {
	src := []byte(`const key = 'dynamic';
const appRouter = createTRPCRouter({
  [key]: publicProcedure.query(() => true),
  'static': publicProcedure.query(() => true),
});`)
	result, err := NewTypeScriptExtractor().Extract("trpc-key.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	var staticCount int
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkTRPC {
			continue
		}
		if node.Meta[basetypes.MetaPath] != "appRouter.static" {
			t.Fatalf("dynamic key became a tRPC route: %#v", node)
		}
		staticCount++
	}
	if staticCount != 1 {
		t.Fatalf("static procedure count = %d, want 1", staticCount)
	}
}

// TestTSTRPCProviderRequiresCallableRouterMember checks provider proof.
func TestTSTRPCProviderRequiresCallableRouterMember(t *testing.T) {
	src := []byte(`const appRouter = createTRPCRouter({
  noArg: publicProcedure.query(),
  literal: publicProcedure.query(123),
  valid: publicProcedure.mutation(() => true),
});
const other = {fake: publicProcedure.query(() => true)};
publicProcedure.query(() => true);`)
	result, err := NewTypeScriptExtractor().Extract("trpc-provider-proof.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkTRPC {
			continue
		}
		if node.Meta[basetypes.MetaPath] != "appRouter.valid" || node.StartLine != 4 {
			t.Fatalf("unproven tRPC provider: %#v", node)
		}
		count++
	}
	if count != 1 {
		t.Fatalf("confirmed tRPC provider count=%d, want 1", count)
	}
}

// TestTSTRPCEscapedProcedureKeyStaysUnconfirmed checks raw escape evidence.
func TestTSTRPCEscapedProcedureKeyStaysUnconfirmed(t *testing.T) {
	src := []byte(`const appRouter = createTRPCRouter({
  'sta\x74ic': publicProcedure.query(() => true),
  'plain': publicProcedure.query(() => true),
});`)
	result, err := NewTypeScriptExtractor().Extract("trpc-escaped-key.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkTRPC {
			continue
		}
		if node.Meta[basetypes.MetaPath] != "appRouter.plain" {
			t.Fatalf("unverified tRPC key: %#v", node.Meta)
		}
		count++
	}
	if count != 1 {
		t.Fatalf("confirmed tRPC procedures=%d, want 1", count)
	}
}
