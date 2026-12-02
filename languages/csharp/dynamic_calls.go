package csharp

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

const (
	csharpReflectionInvokeName = "Invoke"
	csharpReflectionLookupName = "GetMethod"
)

// csharpReflectionLookup selects GetMethod from the actual Invoke receiver.
func csharpReflectionLookup(call *tsitter.Node, src []byte) *tsitter.Node {
	if call == nil {
		return nil
	}
	lookup, _ := csharpCallMemberParts(call.ChildByFieldName(operationFunctionField))
	if lookup == nil || lookup.Type() != operationSyntaxInvocationExpression {
		return nil
	}
	_, name := csharpCallMemberParts(lookup.ChildByFieldName(operationFunctionField))
	if name == nil || name.Content(src) != csharpReflectionLookupName {
		return nil
	}
	return lookup
}

// emitCSharpReflectionCall emits GetMethod(...).Invoke(...) as one dynamic fact.
func (h *CSharpHandler) emitCSharpReflectionCall(c csharpDeferredCall, callerID string, src []byte, em *tsemitter.NodeEmitter) bool {
	if c.node == nil || !c.isMember || c.name != csharpReflectionInvokeName {
		return false
	}
	expression := c.node.Content(src)
	lookup := csharpReflectionLookup(c.node, src)
	if lookup == nil {
		return false
	}
	arguments := lookup.ChildByFieldName(operationArgumentsField)
	if arguments == nil {
		return false
	}
	key, keyKind, ok := csharpReflectionKey(csharpReflectionLookupName + arguments.Content(src))
	if !ok {
		return false
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: key, Method: key, Language: basetypes.LanguageCSharp, IsResolved: false, ArgCount: c.argCount}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.node, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

	dynamicdispatch.StampFact(edge, basetypes.DynamicCallFact{
		Mechanism: basetypes.DynamicMechanismReflection, Expression: expression,
		Key: key, KeyKind: keyKind, Receiver: c.receiver,
		FilePath: em.FilePath, Line: c.line,
	})
	em.Result.AddEdge(edge)
	return true
}

func csharpReflectionKey(expression string) (string, basetypes.DynamicKeyKind, bool) {
	start := strings.Index(expression, "GetMethod(")
	if start < 0 {
		return "", basetypes.DynamicKeyUnknown, false
	}
	value := strings.TrimSpace(expression[start+len("GetMethod("):])
	if key, ok := csharpNameofKey(value); ok {
		return key, basetypes.DynamicKeyConstant, true
	}
	if isCSharpIdentifier(value) {
		return value, basetypes.DynamicKeyConstant, true
	}
	if len(value) < 2 || value[0] != '"' {
		return "", basetypes.DynamicKeyUnknown, false
	}
	end := strings.IndexByte(value[1:], '"')
	if end < 0 {
		return "", basetypes.DynamicKeyUnknown, false
	}
	key, err := strconv.Unquote(value[:end+2])
	if err == nil && key != "" {
		return key, basetypes.DynamicKeyLiteral, true
	}
	return "", basetypes.DynamicKeyUnknown, false
}

func csharpNameofKey(value string) (string, bool) {
	if !strings.HasPrefix(value, "nameof(") {
		return "", false
	}
	end := strings.IndexByte(value, ')')
	if end <= len("nameof(") {
		return "", false
	}
	parts := strings.Split(strings.TrimSpace(value[len("nameof("):end]), ".")
	for _, part := range parts {
		if !isCSharpIdentifier(part) {
			return "", false
		}
	}
	return parts[len(parts)-1], true
}

func isCSharpIdentifier(value string) bool {
	if value == "" || (value[0] < 'A' || value[0] > 'Z') && (value[0] < 'a' || value[0] > 'z') && value[0] != '_' {
		return false
	}
	for i := 1; i < len(value); i++ {
		ch := value[i]
		if (ch < 'A' || ch > 'Z') && (ch < 'a' || ch > 'z') && (ch < '0' || ch > '9') && ch != '_' {
			return false
		}
	}
	return true
}
