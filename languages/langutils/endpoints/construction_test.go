package endpoints

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestEmitConstructionCallPreservesInvocationIdentity(t *testing.T) {
	result := &basetypes.ExtractionResult{}
	emitter := &tsemitter.NodeEmitter{FilePath: "Use.java", Language: basetypes.LanguageJava, Result: result}
	fact := basetypes.CallFact{
		Caller: "owner", Callee: "target", CallSiteID: "site", OccurrenceID: "site\x00span:12:29",
		CalleeNode: basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: "Client", Method: "Client", Language: basetypes.LanguageJava},
		CallLine:   5, CallCol: 7,
	}

	EmitConstructionCall(emitter, fact)

	require.Len(t, result.Edges, 1)
	call := result.Edges[0]
	require.Equal(t, basetypes.EdgeCalls, call.Kind)
	require.Equal(t, fact.CallSiteID, call.Meta[basetypes.MetaCallSiteID])
	require.Equal(t, fact.OccurrenceID, call.Meta[basetypes.MetaOccurrenceID])
	require.Equal(t, true, call.Meta[basetypes.MetaIsConstructor])
}
