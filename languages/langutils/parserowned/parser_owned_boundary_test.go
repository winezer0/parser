package parserowned

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestMaterializeParserOwnedEndpointsKeepsCrossFileDynamicTargetUnresolved(t *testing.T) {
	callerID := basetypes.ToNode{
		NodeKind: basetypes.KindFunction, Name: "handler", FilePath: "app.ts",
		StartLine: 1, Language: basetypes.LanguageTypeScript, IsResolved: true,
	}.ToNodeID()

	cases := []struct {
		name string
		kind basetypes.EdgeKind
		to   basetypes.ToNode
	}{
		{
			name: "cross-file function",
			kind: basetypes.EdgeCalls,
			to: basetypes.ToNode{
				NodeKind: basetypes.KindFunction, Name: "findUser", PkgName: "services/user",
				Language: basetypes.LanguageTypeScript, IsResolved: false,
			},
		},
		{
			name: "first-party inherited type",
			kind: basetypes.EdgeExtends,
			to: basetypes.ToNode{
				NodeKind: basetypes.KindType, Name: "BaseView", PkgName: "app/ui",
				Language: basetypes.LanguageTypeScript, IsResolved: false,
			},
		},
		{
			name: "dynamic receiver method",
			kind: basetypes.EdgeCalls,
			to: basetypes.ToNode{
				NodeKind: basetypes.KindMethod, Name: "render", TypeName: "Widget",
				Language: basetypes.LanguageTypeScript, IsResolved: false,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := &basetypes.ExtractionResult{}
			targetID := tc.to.ToNodeID()
			result.AddEdge(&basetypes.Edge{
				From: callerID, To: targetID, Kind: tc.kind,
				SourceFile: "app.ts", Line: 2,
			})

			em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Root: nil, FilePath: "app.ts", FileID: "app.ts", Language: basetypes.LanguageTypeScript, Result: result})
			MaterializeParserOwnedEndpoints(em)

			if result.Edges[0].To != targetID {
				t.Fatalf("resolver-owned endpoint should remain unresolved: want %s, got %s", targetID, result.Edges[0].To)
			}
			if len(result.Nodes) != 0 {
				t.Fatalf("resolver-owned endpoint should not create parser-owned nodes: %#v", result.Nodes)
			}
		})
	}
}
