package kotlin

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

const (
	kotlinReflectionLookupName         = "getMethod"
	kotlinReflectionDeclaredLookupName = "getDeclaredMethod"
)

// kotlinReflectionLookup selects the actual lookup expression receiving invoke.
func kotlinReflectionLookup(node *tsitter.Node, src []byte) *tsitter.Node {
	lookup := kotlinCallReceiverNode(node)
	if lookup == nil || lookup.Type() != operationSyntaxCallExpression {
		return nil
	}
	name := kotlinNavigationFieldName(lookup.NamedChild(0), src)
	if name != kotlinReflectionLookupName && name != kotlinReflectionDeclaredLookupName {
		return nil
	}
	return lookup
}

// kotlinSourceReflectionLookup passes selected receiver evidence to the shared priority policy.
func kotlinSourceReflectionLookup(call kotlinDeferredCall, src []byte, aliases kotlinAliasMap, em *tsemitter.NodeEmitter) bool {
	lookup := kotlinReflectionLookup(call.node, src)
	if lookup == nil {
		return false
	}
	receiver := kotlinSimpleReceiverName(kotlinCallReceiverNode(lookup), src)
	typeName := kotlinReceiverTypeForCall(lookup, receiver, aliases, src, em.Result.LexicalIndex)
	return dynamicdispatch.PreferSourceCall(em.Result, dynamicdispatch.SourceCallEvidence{
		SourceFile: em.FilePath, ReceiverType: typeName, ReceiverEvidence: basetypes.ReceiverEvidenceTyped,
		Method: kotlinNavigationFieldName(lookup.NamedChild(0), src),
	})
}

func kotlinDynamicCallKey(node *tsitter.Node, method string, src []byte) (string, string) {
	if node == nil || method != "invoke" {
		return "", ""
	}
	lookup := kotlinReflectionLookup(node, src)
	if lookup == nil {
		return "", ""
	}
	arguments := kotlinFindValueArguments(lookup)
	if arguments == nil {
		return "", ""
	}
	expression := kotlinNavigationFieldName(lookup.NamedChild(0), src) + arguments.Content(src)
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
