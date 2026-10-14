package typescript

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func TestTSSQLCallsitesKeepSameLineOwners(t *testing.T) {
	const source = `function first(client: any) { client.rpc('first_fn'); } function second(client: any) { client.rpc('second_fn'); }`
	result, err := NewTypeScriptExtractor().Extract("rpc.ts", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindFunction && (node.Name == "first" || node.Name == "second") {
			owners[node.Name] = node.ID
		}
	}
	got := map[string]string{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && len(edge.Vias) == 1 && edge.Vias[0] == basetypes.ViaSQLCallsite {
			got[edge.Meta[basetypes.MetaSQLFunction].(string)] = edge.From
		}
	}
	if owners["first"] == "" || owners["second"] == "" || got["first_fn"] != owners["first"] || got["second_fn"] != owners["second"] {
		t.Fatalf("SQL owners=%v, want first=%s second=%s", got, owners["first"], owners["second"])
	}
}
