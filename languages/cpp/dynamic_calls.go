package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/callsutils"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
)

// emitCppDynamicCall retains literal symbol lookup evidence without guessing function-pointer names.
func emitCppDynamicCall(em *tsemitter.NodeEmitter, call cppDeferredCall, callerID string, src []byte, meta map[string]any) bool {
	if call.node == nil || call.isMember || call.isNew {
		return false
	}
	expression := call.node.Content(src)
	key := callsutils.CSymbolLookupKey(call.node, src)
	if key == "" {
		return false
	}
	toNode := basetypes.ToNode{Name: key, Language: basetypes.LanguageCpp, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: call.argCount}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: meta, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

	dynamicdispatch.StampFact(edge, basetypes.DynamicCallFact{
		Mechanism: basetypes.DynamicMechanismSymbolLookup, Expression: expression, Key: key,
		KeyKind: basetypes.DynamicKeyLiteral, FilePath: em.FilePath, Line: call.line,
	})
	em.Result.AddEdge(edge)
	return true
}
