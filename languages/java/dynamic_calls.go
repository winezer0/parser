package java

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// emitJavaReflectionCall emits getMethod(...).invoke(...) as one dynamic fact.
func (h *JavaHandler) emitJavaReflectionCall(c javaDeferredCall, callerID string, src []byte, em *tsemitter.NodeEmitter) bool {
	if c.callNode == nil || !c.isSelector || c.name != "invoke" {
		return false
	}
	expression := c.callNode.Content(src)
	key, ok := javaReflectionKey(expression)
	if !ok {
		return false
	}
	toNode := basetypes.ToNode{NodeKind: basetypes.KindMethod, Name: key, Method: key, Language: basetypes.LanguageJava, IsResolved: false, ArgCount: c.argCount}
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

func javaReflectionKey(expression string) (string, bool) {
	for _, marker := range []string{"getMethod(", "getDeclaredMethod("} {
		start := strings.Index(expression, marker)
		if start < 0 {
			continue
		}
		value := strings.TrimSpace(expression[start+len(marker):])
		if len(value) < 2 || value[0] != '"' {
			continue
		}
		end := strings.IndexByte(value[1:], '"')
		if end < 0 {
			continue
		}
		key, err := strconv.Unquote(value[:end+2])
		if err == nil && key != "" {
			return key, true
		}
	}
	return "", false
}
