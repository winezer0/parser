package php

import (
	"regexp"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

var phpDynamicStringPattern = regexp.MustCompile(`[\x27\x22]([^\x27\x22]+)[\x27\x22]`)

func phpCaptureDynamicMemberCall(node *tsitter.Node, src []byte) phpDeferredCall {
	call := phpCaptureMemberCall(node, src)
	call.isDynamic = true
	call.dynamicMechanism = basetypes.DynamicMechanismDynamicProperty
	call.dynamicKey = strings.Trim(strings.TrimSpace(call.name), "$")
	call.dynamicKeyKind = basetypes.DynamicKeyUnknown
	return call
}

func phpDynamicFunctionCall(name, expression string) (string, basetypes.DynamicCallMechanism, bool) {
	switch strings.TrimSpace(name) {
	case "call_user_func", "call_user_func_array", "forward_static_call", "forward_static_call_array":
		matches := phpDynamicStringPattern.FindAllStringSubmatch(expression, -1)
		if len(matches) == 0 {
			return "", basetypes.DynamicMechanismFunctionPointer, true
		}
		key := matches[0][1]
		if len(matches) > 1 && (strings.Contains(expression, "[") || strings.Contains(expression, "array(")) {
			key = matches[len(matches)-1][1]
		}
		return key, basetypes.DynamicMechanismFunctionPointer, key != ""
	default:
		return "", "", false
	}
}

// emitPhpDynamicCall supplies lexical metadata when the dynamic edge is constructed.
func emitPhpDynamicCall(em *tsemitter.NodeEmitter, call phpDeferredCall, callerID string, src []byte, meta map[string]any) bool {
	if !call.isDynamic || (call.dynamicKey == "" && call.dynamicMechanism != basetypes.DynamicMechanismFunctionPointer) {
		return false
	}
	kind := basetypes.KindFunction
	name := call.dynamicKey
	if name == "" {
		name = "*"
	}
	toNode := basetypes.ToNode{Name: name, NodeKind: kind, Language: basetypes.LanguagePHP, IsResolved: false, ArgCount: call.argCount}
	if call.isMember {
		kind = basetypes.KindMethod
		toNode = basetypes.ToNode{Name: name, Method: name, TypeName: "*", NodeKind: kind, Language: basetypes.LanguagePHP, IsResolved: false, ArgCount: call.argCount}
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: call.line, SourceNode: call.node, Meta: meta, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

	keyKind := call.dynamicKeyKind
	if keyKind == "" {
		keyKind = basetypes.DynamicKeyLiteral
		if call.dynamicKey == "" {
			keyKind = basetypes.DynamicKeyUnknown
		}
	}
	dynamicdispatch.StampFact(edge, basetypes.DynamicCallFact{
		Mechanism: call.dynamicMechanism, Expression: nodeContent(call.node, src),
		Key: call.dynamicKey, KeyKind: keyKind, Receiver: call.receiver,
		FilePath: em.FilePath, Line: call.line,
	})
	em.Result.AddEdge(edge)
	return true
}

func nodeContent(node *tsitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	value := node.Content(src)
	if len(value) > 512 {
		return value[:512]
	}
	return value
}
