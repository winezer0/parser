package kotlin

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

func kotlinDynamicCallKey(node *tsitter.Node, method string, src []byte) (string, string) {
	if node == nil || method != "invoke" {
		return "", ""
	}
	expression := node.Content(src)
	for _, marker := range []string{"getMethod(", "getDeclaredMethod("} {
		if key, ok := quotedCallArgument(expression, marker); ok {
			return key, string(basetypes.DynamicMechanismReflection)
		}
	}
	return "", ""
}

func quotedCallArgument(expression, marker string) (string, bool) {
	start := strings.Index(expression, marker)
	if start < 0 {
		return "", false
	}
	value := strings.TrimSpace(expression[start+len(marker):])
	if value == "" || value[0] != '"' {
		return "", false
	}
	end := strings.IndexByte(value[1:], '"')
	if end < 0 {
		return "", false
	}
	key, err := strconv.Unquote(value[:end+2])
	return key, err == nil && key != ""
}

func (h *KtHandler) emitKotlinDynamicCall(em *tsemitter.NodeEmitter, call kotlinDeferredCall, callerID string) {
	if call.dynamicKey == "" {
		return
	}
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindMethod, Name: call.dynamicKey, Method: call.dynamicKey,
		Language: basetypes.LanguageKotlin, IsResolved: false,
		ArgCount: kotlinArgCountByName(em.Result, callerID, call.dynamicKey),
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

	dynamicdispatch.StampFact(edge, basetypes.DynamicCallFact{
		Mechanism:  basetypes.DynamicCallMechanism(call.dynamicMechanism),
		Expression: call.dynamicExpression, Key: call.dynamicKey, KeyKind: basetypes.DynamicKeyLiteral,
		Receiver: call.receiver, FilePath: em.FilePath, Line: call.line,
	})
	em.Result.AddEdge(edge)
}
