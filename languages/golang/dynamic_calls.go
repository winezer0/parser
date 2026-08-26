package golang

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
)

// emitGoDynamicCallEdge emits a reflection fact for MethodByName(...).Call(...).
func (h *GoHandler) emitGoDynamicCallEdge(c goDeferredCall, callerID string, tenv typeEnv, src []byte, em *tsemitter.NodeEmitter) bool {
	if c.callNode == nil || !c.isSelector || c.method != "Call" {
		return false
	}
	expression := c.callNode.Content(src)
	key, ok := goMethodByNameKey(expression)
	if !ok {
		return false
	}
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindMethod, Method: key, Name: key,
		Language: basetypes.LanguageGo, ScopeID: parserContextScopeID(em.Context), IsResolved: false,
		ArgCount: langutils.CountFieldArguments(c.callNode, "arguments"),
	}
	edge := basetypes.MakeEdge(callerID, toNode, basetypes.EdgeCalls, em.FilePath, c.line)
	edge.Source = basetypes.SourceUnknown
	fact := basetypes.DynamicCallFact{
		Mechanism: basetypes.DynamicMechanismReflection, Expression: expression,
		Key: key, KeyKind: basetypes.DynamicKeyLiteral, Receiver: c.receiver,
		FilePath: em.FilePath, Line: c.line,
	}
	if receiverType, found := tenv[c.receiver]; found && receiverType != "" {
		fact.ReceiverType = basetypes.TypeEvidence{Name: receiverType, Level: basetypes.TypeEvidenceInferred, Source: "go_type_env", Language: basetypes.LanguageGo}
	}
	basetypes.StampDynamicCallFact(edge, fact)
	em.Result.AddEdge(em.PrepareEdge(edge))
	return true
}

func goMethodByNameKey(expression string) (string, bool) {
	marker := "MethodByName("
	start := strings.Index(expression, marker)
	if start < 0 {
		return "", false
	}
	value := strings.TrimSpace(expression[start+len(marker):])
	if len(value) == 0 || value[0] != '"' {
		return "", false
	}
	end := strings.IndexByte(value[1:], '"')
	if end < 0 {
		return "", false
	}
	end++
	key, err := strconv.Unquote(value[:end+1])
	return key, err == nil && key != ""
}
