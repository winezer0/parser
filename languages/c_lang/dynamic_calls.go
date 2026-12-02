package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/callsutils"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
)

// emitCDynamicCall supplies lexical metadata before stamping the explicit dynamic boundary.
func emitCDynamicCall(em *tsemitter.NodeEmitter, call cDeferredCall, callerID string, src []byte) bool {
	if call.node == nil {
		return false
	}
	expression := call.node.Content(src)
	key := callsutils.CSymbolLookupKey(call.node, src)
	if key == "" {
		return false
	}
	toNode := basetypes.ToNode{Name: key, Language: basetypes.LanguageC, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: call.argCount}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}, Meta: map[string]any{basetypes.MetaLexicalName: call.name, basetypes.MetaLexicalNamespace: "", basetypes.MetaLexicalState: basetypes.LexicalUnknown}})

	dynamicdispatch.StampFact(edge, basetypes.DynamicCallFact{
		Mechanism: basetypes.DynamicMechanismSymbolLookup, Expression: expression, Key: key,
		KeyKind: basetypes.DynamicKeyLiteral, FilePath: em.FilePath, Line: call.line,
	})
	em.Result.AddEdge(edge)
	return true
}
