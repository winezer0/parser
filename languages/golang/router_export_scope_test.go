package golang

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestGoRouterExportPreservesFunctionOwner checks export, route and emits ownership together.
func TestGoRouterExportPreservesFunctionOwner(t *testing.T) {
	for _, source := range []string{
		`package admin
import "github.com/go-chi/chi/v5"
func Router() chi.Router { router := chi.NewRouter(); router.Get("/users", handler); return router }`,
		`package admin
import "github.com/go-chi/chi/v5"
func Router() chi.Router {
 router := chi.NewRouter()
 router.Get("/users", handler)
 return router
}`,
	} {
		t.Run(source, func(t *testing.T) {
			result, err := NewGoExtractor().Extract("admin/routes.go", []byte(source), nil)
			require.NoError(t, err)
			var owner, emittedOwner string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindFunction && node.Name == "Router" {
					emittedOwner = node.ID
					require.Equal(t, 1, node.StartCol)
					owner = (basetypes.ToNode{IsResolved: true, NodeKind: basetypes.KindFunction, Name: node.Name, FilePath: node.FilePath, StartLine: node.StartLine, StartCol: node.StartCol, PkgName: node.PkgName}).ToNodeID()
				}
			}
			require.NotEmpty(t, owner)
			operations := map[string]bool{}
			for _, node := range result.Nodes {
				if node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRouterFact {
					continue
				}
				require.Equal(t, owner, node.Meta[basetypes.MetaRouterScopeID])
				operations[node.Meta[basetypes.MetaRouterOperation].(string)] = true
				var emitters []string
				for _, edge := range result.Edges {
					if edge.Kind == basetypes.EdgeEmits && edge.To == node.ID {
						emitters = append(emitters, edge.From)
					}
				}
				require.Equal(t, []string{emittedOwner}, emitters)
			}
			require.Equal(t, map[string]bool{basetypes.RouterOperationCreate: true, basetypes.RouterOperationRoute: true, basetypes.RouterOperationExport: true}, operations)
		})
	}
}
