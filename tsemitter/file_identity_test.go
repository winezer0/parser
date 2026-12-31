package tsemitter

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestNodeEmitterPreservesEncodedFileIdentity separates physical paths from encoded symbol fields.
func TestNodeEmitterPreservesEncodedFileIdentity(t *testing.T) {
	for _, pkg := range []string{`App\Http\Controllers`, `App\名前[%]\Controllers`, "plain"} {
		t.Run(pkg, func(t *testing.T) {
			file := basetypes.PrepareFileNode(basetypes.FileNodeSpec{
				Name: "Routes.php", FilePath: `src\Routes.php`, Language: basetypes.LanguagePHP, PkgName: pkg,
			}, nil)
			em := NewNodeEmitter(NodeEmitterConfig{FilePath: `src\Routes.php`, FileID: file.ID, Language: basetypes.LanguagePHP})
			require.Equal(t, "src/Routes.php", em.FilePath)
			require.Equal(t, file.ID, em.FileID)
			target := basetypes.ToNode{NodeKind: basetypes.KindType, Name: "Controller", PkgName: pkg, Language: basetypes.LanguagePHP, IsResolved: true}
			edge := em.Edge(EdgeSpec{From: em.FileID, To: target, Kind: basetypes.EdgeDefines})
			require.Equal(t, file.ID, edge.From)
			require.Equal(t, pkg, file.PkgName)
			require.True(t, file.HasNativeIdentity())
			require.Equal(t, target.ToNodeID(), edge.To)
		})
	}
}
