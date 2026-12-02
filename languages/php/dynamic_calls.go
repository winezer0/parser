package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	phplexical "github.com/winezer0/parser/languages/php/lexical"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

const (
	phpCallbackArraySyntax    = "array_creation_expression"
	phpCallbackElementSyntax  = "array_element_initializer"
	phpCallbackArgumentSyntax = "argument"
	phpCallbackParameterName  = "callback"
	phpCallbackCommentSyntax  = "comment"
)

func phpCaptureDynamicMemberCall(node *tsitter.Node, src []byte) phpDeferredCall {
	call := phpCaptureMemberCall(node, src)
	call.isDynamic = true
	call.dynamicMechanism = basetypes.DynamicMechanismDynamicProperty
	call.dynamicKey = strings.Trim(strings.TrimSpace(call.name), "$")
	call.dynamicKeyKind = basetypes.DynamicKeyUnknown
	return call
}

func phpDynamicFunctionCall(name string, node *tsitter.Node, src []byte) (string, basetypes.DynamicCallMechanism, bool) {
	switch strings.TrimSpace(name) {
	case "call_user_func", "call_user_func_array", "forward_static_call", "forward_static_call_array":
		callback := phpCallbackArgument(node, src)
		if callback == nil {
			return "", basetypes.DynamicMechanismFunctionPointer, true
		}
		return phpCallbackKey(callback, src), basetypes.DynamicMechanismFunctionPointer, true
	default:
		return "", "", false
	}
}

// phpCallbackArgument accepts the first positional or explicitly named callback slot.
func phpCallbackArgument(call *tsitter.Node, src []byte) *tsitter.Node {
	if call == nil {
		return nil
	}
	arguments := call.ChildByFieldName("arguments")
	if arguments == nil || arguments.NamedChildCount() > phpCallArgumentEvidenceLimit {
		return nil
	}
	var callback *tsitter.Node
	first := true
	for i := 0; i < int(arguments.NamedChildCount()); i++ {
		argument := arguments.NamedChild(i)
		if argument.Type() == phpCallbackCommentSyntax {
			continue
		}
		if argument.Type() != phpCallbackArgumentSyntax || argument.NamedChildCount() == 0 {
			return nil
		}
		name := argument.ChildByFieldName("name")
		if (name == nil && first) || (name != nil && name.Content(src) == phpCallbackParameterName) {
			if callback != nil {
				return nil
			}
			callback = argument.NamedChild(int(argument.NamedChildCount()) - 1)
		}
		first = false
	}
	return callback
}

// phpCallbackKey selects the method slot of a literal callable array before decoding its name.
func phpCallbackKey(callback *tsitter.Node, src []byte) string {
	if callback.Type() == phpCallbackArraySyntax {
		if callback.NamedChildCount() != 2 {
			return ""
		}
		method := callback.NamedChild(1)
		if method.Type() != phpCallbackElementSyntax || method.NamedChildCount() != 1 {
			return ""
		}
		callback = method.NamedChild(0)
	}
	return phplexical.CallableStringLiteral(callback, src)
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
