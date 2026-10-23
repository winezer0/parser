package c_lang

import (
	"regexp"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
)

var cDynamicSymbolPattern = regexp.MustCompile(`(?:dlsym|GetProcAddress)\s*\([^,]+,\s*[\x27\x22]([^\x27\x22]+)[\x27\x22]`)

// emitCDynamicCall supplies lexical metadata before stamping the explicit dynamic boundary.
func emitCDynamicCall(em *tsemitter.NodeEmitter, call cDeferredCall, callerID string, src []byte) bool {
	if call.node == nil {
		return false
	}
	expression := call.node.Content(src)
	key := ""
	mechanism := basetypes.DynamicCallMechanism("")
	if match := cDynamicSymbolPattern.FindStringSubmatch(expression); len(match) == 2 {
		key = match[1]
		mechanism = basetypes.DynamicMechanismSymbolLookup
	}
	if key == "" {
		return false
	}
	toNode := basetypes.ToNode{Name: key, Language: basetypes.LanguageC, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: call.argCount}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}, Meta: map[string]any{basetypes.MetaLexicalName: call.name, basetypes.MetaLexicalNamespace: "", basetypes.MetaLexicalState: basetypes.LexicalUnknown}})

	dynamicdispatch.StampFact(edge, basetypes.DynamicCallFact{
		Mechanism: mechanism, Expression: expression, Key: key,
		KeyKind: basetypes.DynamicKeyLiteral, FilePath: em.FilePath, Line: call.line,
	})
	em.Result.AddEdge(edge)
	return true
}
