package rust

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
)

var rustDynamicSymbolPattern = regexp.MustCompile(`(?:get|dlsym)\s*:{0,2}\s*(?:<[^>]*>)?\s*\(\s*(?:b)?"([^"]+)"`)

func rustDynamicSymbolKey(expression string) (string, bool) {
	match := rustDynamicSymbolPattern.FindStringSubmatch(expression)
	if len(match) == 2 && match[1] != "" {
		return match[1], true
	}
	return "", false
}

func rustFunctionPointerName(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	return strings.HasPrefix(name, "fp") || strings.Contains(name, "callback") || strings.HasSuffix(name, "_fn")
}

func rustDynamicCall(call rustDeferredCall, src []byte) (basetypes.DynamicCallMechanism, string, bool) {
	if call.isDynamic && call.dynamicKey != "" {
		return basetypes.DynamicMechanismSymbolLookup, call.dynamicKey, true
	}
	if call.node == nil {
		return "", "", false
	}
	expression := call.node.Content(src)
	if key, ok := rustDynamicSymbolKey(expression); ok && call.isSelector && call.name == "call" {
		return basetypes.DynamicMechanismSymbolLookup, key, true
	}
	if call.name != "" && !call.isSelector && rustFunctionPointerName(call.name) {
		return basetypes.DynamicMechanismFunctionPointer, call.name, true
	}
	return "", "", false
}

func (h *RustHandler) emitRustDynamicCall(em *tsemitter.NodeEmitter, call rustDeferredCall, callerID string, src []byte) bool {
	mechanism, key, ok := rustDynamicCall(call, src)
	if !ok {
		return false
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: key, Language: basetypes.LanguageRust, IsResolved: false}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, ArgCount: rustArgCountByName(em.Result, key), Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})
	dynamicdispatch.StampFact(edge, basetypes.DynamicCallFact{
		Mechanism: mechanism, Expression: call.node.Content(src), Key: key,
		KeyKind: basetypes.DynamicKeyLiteral, FilePath: em.FilePath, Line: call.line,
	})
	em.Result.AddEdge(edge)
	return true
}

func rustUnquoteSymbol(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "b")
	key, err := strconv.Unquote(value)
	if err != nil {
		return ""
	}
	return key
}
