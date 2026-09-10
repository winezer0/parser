package c_lang

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
)

var cDynamicSymbolPattern = regexp.MustCompile(`(?:dlsym|GetProcAddress)\s*\([^,]+,\s*[\x27\x22]([^\x27\x22]+)[\x27\x22]`)

func cFunctionPointerName(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	return strings.HasPrefix(name, "fp") || strings.Contains(name, "callback") || strings.HasSuffix(name, "_fn")
}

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
	} else if cFunctionPointerName(call.name) {
		key = call.name
		mechanism = basetypes.DynamicMechanismFunctionPointer
	}
	if key == "" {
		return false
	}
	toNode := basetypes.ToNode{Name: key, Language: basetypes.LanguageC, NodeKind: basetypes.KindFunction, IsResolved: false, ArgCount: call.argCount}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

	dynamicdispatch.StampFact(edge, basetypes.DynamicCallFact{
		Mechanism: mechanism, Expression: expression, Key: key,
		KeyKind: basetypes.DynamicKeyLiteral, FilePath: em.FilePath, Line: call.line,
	})
	em.Result.AddEdge(edge)
	return true
}
