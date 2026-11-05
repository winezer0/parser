package pipeline

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// TestConservativeReferenceSources isolates lexical owner, allocation and source order.
func TestConservativeReferenceSources(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{Result: result, FilePath: "f.py"})
	for _, test := range []struct {
		owner, object, file, target string
		line, col                   int
	}{
		{"owner", "object", "f.py", "earlier", 2, 1},
		{"owner", "object", "f.py", "same line", 3, 2},
		{"owner", "object", "f.py", "same point", 3, 4},
		{"owner", "object", "f.py", "later", 4, 1},
		{"other", "object", "f.py", "other owner", 1, 1},
		{"owner", "other", "f.py", "other allocation", 1, 1},
		{"owner", "object", "other.py", "other file", 1, 1},
	} {
		result.Nodes = append(result.Nodes, &basetypes.Node{FilePath: test.file, StartLine: test.line, StartCol: test.col,
			Meta: map[string]any{basetypes.MetaValueAccess: basetypes.ValueAccessBind, basetypes.MetaCallerCallable: test.owner,
				basetypes.MetaMemoryLocation: test.object, basetypes.MetaValueBindingTarget: test.target}})
	}
	result.Nodes = append(result.Nodes, nil, &basetypes.Node{})
	read := &basetypes.Node{FilePath: "f.py", StartLine: 3, StartCol: 4, Meta: map[string]any{basetypes.MetaCallerCallable: "owner"}}
	require.Equal(t, []string{"earlier", "same line"}, conservativeReferenceSources(read, "object", conservativeReferences(em)))
	read.Meta[basetypes.MetaContainerKeyState] = basetypes.ValueKeyKnown
	require.Empty(t, conservativeReferenceSources(read, "object", conservativeReferences(em)))
	result.Edges = append(result.Edges, nil, &basetypes.Edge{Kind: basetypes.EdgeReturnsTo, To: "earlier",
		Meta: map[string]any{basetypes.MetaReturnsToCall: true}})
	require.Equal(t, []string{"earlier"}, conservativeReferenceSources(read, "object", conservativeReferences(em)))
}
