package csharp

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// emitCSharpReflectionCall emits GetMethod(...).Invoke(...) as one dynamic fact.
func (h *CSharpHandler) emitCSharpReflectionCall(c csharpDeferredCall, callerID string, src []byte, em *tsemitter.NodeEmitter) bool {
	if c.node == nil || !c.isMember || c.name != "Invoke" {
		return false
	}
	expression := c.node.Content(src)
	key, ok := csharpReflectionKey(expression)
	if !ok {
		return false
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: key, Method: key, Language: basetypes.LanguageCSharp, IsResolved: false, ArgCount: c.argCount}
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
	edge.Source = basetypes.SourceUnknown
	basetypes.StampDynamicCallFact(edge, basetypes.DynamicCallFact{
		Mechanism: basetypes.DynamicMechanismReflection, Expression: expression,
		Key: key, KeyKind: basetypes.DynamicKeyLiteral, Receiver: c.receiver,
		FilePath: em.FilePath, Line: c.line,
	})
	em.Result.AddEdge(em.PrepareEdge(edge))
	return true
}

func csharpReflectionKey(expression string) (string, bool) {
	start := strings.Index(expression, "GetMethod(")
	if start < 0 {
		return "", false
	}
	value := strings.TrimSpace(expression[start+len("GetMethod("):])
	if len(value) < 2 || value[0] != '"' {
		return "", false
	}
	end := strings.IndexByte(value[1:], '"')
	if end < 0 {
		return "", false
	}
	key, err := strconv.Unquote(value[:end+2])
	return key, err == nil && key != ""
}
