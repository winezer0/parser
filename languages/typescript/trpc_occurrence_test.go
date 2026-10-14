package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestTSTRPCContractKeepsProviderAndConsumers checks distinct RPC occurrences.
func TestTSTRPCContractKeepsProviderAndConsumers(t *testing.T) {
	src := []byte(`const appRouter = createTRPCRouter({user: publicProcedure.query(() => 1)});
const first = trpc.appRouter.user.useQuery();
const second = trpc.appRouter.user.useQuery();`)
	result, err := NewTypeScriptExtractor().Extract("trpc-occurrences.ts", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	lines := map[int]bool{}
	ids := map[string]bool{}
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindEvent || node.Meta[basetypes.MetaFramework] != basetypes.FrameworkTRPC || node.Meta[basetypes.MetaPath] != "appRouter.user" {
			continue
		}
		if ids[node.ID] {
			t.Fatalf("duplicate RPC occurrence ID %s", node.ID)
		}
		ids[node.ID] = true
		lines[node.StartLine] = true
	}
	if !lines[1] || !lines[2] || !lines[3] || len(lines) != 3 {
		t.Fatalf("RPC occurrences at lines %v", lines)
	}
}
