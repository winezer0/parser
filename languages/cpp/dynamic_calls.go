package cpp

import (
	"regexp"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
)

var cppDynamicSymbolPattern = regexp.MustCompile(`(?:dlsym|GetProcAddress)\s*\([^,]+,\s*[\x27\x22]([^\x27\x22]+)[\x27\x22]`)

// emitCppDynamicCall retains literal symbol lookup evidence without guessing function-pointer names.
func emitCppDynamicCall(em *tsemitter.NodeEmitter, call cppDeferredCall, callerID string, src []byte, meta map[string]any) bool {
	if call.node == nil || call.isMember || call.isNew {
		return false
	}
	expression := call.node.Content(src)
	key := ""
	mechanism := basetypes.DynamicCallMechanism("")
	if match := cppDynamicSymbolPattern.FindStringSubmatch(expression); len(match) == 2 {
		key = match[1]
		mechanism = basetypes.DynamicMechanismSymbolLookup
	}
	if key == "" {
		return false
	}
	toNode := basetypes.ToNode{Name: key, Language: basetypes.LanguageCpp, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: call.argCount}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: meta, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

	dynamicdispatch.StampFact(edge, basetypes.DynamicCallFact{
		Mechanism: mechanism, Expression: expression, Key: key,
		KeyKind: basetypes.DynamicKeyLiteral, FilePath: em.FilePath, Line: call.line,
	})
	em.Result.AddEdge(edge)
	return true
}
