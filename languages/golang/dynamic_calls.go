package golang

import (
	"strconv"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/arity"
	"github.com/winezer0/parser/modelutils/dynamicdispatch"
	"github.com/winezer0/parser/tsemitter"
)

// emitGoDynamicCallEdge emits a reflection fact for MethodByName(...).Call(...).
func (h *GoHandler) emitGoDynamicCallEdge(c goDeferredCall, callerID string, tenv typeEnv, src []byte, em *tsemitter.NodeEmitter) bool {
	if c.callNode == nil || !c.isSelector || c.method != "Call" {
		return false
	}
	expression := c.callNode.Content(src)
	key, keyKind, ok := goMethodByNameKey(expression)
	if !ok {
		return false
	}
	toNode := basetypes.ToNode{
		NodeKind: basetypes.KindMethod, Method: key, Name: key,
		Language: basetypes.LanguageGo, ScopeID: em.ScopeID(), IsResolved: false,
		ArgCount: arity.CountFieldArguments(c.callNode, "arguments"),
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: callerID, To: toNode, Kind: basetypes.EdgeCalls, Line: c.line, SourceNode: c.callNode, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved}})

	fact := basetypes.DynamicCallFact{
		Mechanism: basetypes.DynamicMechanismReflection, Expression: expression,
		Key: key, KeyKind: keyKind, Receiver: c.receiver,
		FilePath: em.FilePath, Line: c.line,
	}
	if receiverType, found := tenv[c.receiver]; found && receiverType != "" {
		fact.ReceiverType = basetypes.TypeEvidence{Name: receiverType, Level: basetypes.TypeEvidenceInferred, Source: "go_type_env", Language: basetypes.LanguageGo}
	}
	dynamicdispatch.StampFact(edge, fact)
	em.Result.AddEdge(edge)
	return true
}

func goMethodByNameKey(expression string) (string, basetypes.DynamicKeyKind, bool) {
	marker := "MethodByName("
	start := strings.Index(expression, marker)
	if start < 0 {
		return "", basetypes.DynamicKeyUnknown, false
	}
	value := strings.TrimSpace(expression[start+len(marker):])
	if len(value) == 0 {
		return "", basetypes.DynamicKeyUnknown, false
	}
	if value[0] != '"' {
		end := strings.IndexByte(value, ')')
		if end < 0 {
			return "", basetypes.DynamicKeyUnknown, false
		}
		key := strings.TrimSpace(value[:end])
		if isGoIdentifier(key) {
			return key, basetypes.DynamicKeyConstant, true
		}
		return "", basetypes.DynamicKeyUnknown, false
	}
	end := strings.IndexByte(value[1:], '"')
	if end < 0 {
		return "", basetypes.DynamicKeyUnknown, false
	}
	end++
	key, err := strconv.Unquote(value[:end+1])
	if err == nil && key != "" {
		return key, basetypes.DynamicKeyLiteral, true
	}
	if isGoIdentifier(value) {
		return value, basetypes.DynamicKeyConstant, true
	}
	return "", basetypes.DynamicKeyUnknown, false
}

func isGoIdentifier(value string) bool {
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
