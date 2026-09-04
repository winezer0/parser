package langutils

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// NormalizeEmptyKindEndpoints Convergs call endpoints of empty kind to explicit unresolved function/method endpoints.
// Parameters: em is the current file emitter; the return value is empty, and the edge endpoints are directly updated in place.
func NormalizeEmptyKindEndpoints(em *tsemitter.NodeEmitter) {
	if em == nil || em.Result == nil {
		return
	}
	for _, edge := range em.Result.Edges {
		if edge == nil {
			continue
		}
		edge.From = normalizeEmptyKindEndpoint(edge.From, edge, em.Language, true, em.ContextSnapshot())
		edge.To = normalizeEmptyKindEndpoint(edge.To, edge, em.Language, false, em.ContextSnapshot())
	}
}

func normalizeEmptyKindEndpoint(id string, edge *basetypes.Edge, lang string, fromSide bool, pc *basetypes.ParserContext) string {
	if id == "" {
		return id
	}
	tn := basetypes.ToNodeFromID(id)
	if tn.NodeKind != "" && tn.Name != "" {
		return id
	}
	if tn.NodeKind != "" && tn.Name == "" && tn.Method != "" {
		tn.Name = tn.Method
		tn.IsResolved = false
		return basetypes.ToNodeIDWithContext(tn, pc)
	}
	if tn.NodeKind != "" || tn.Name == "" || !shouldNormalizeCallableSlot(edge, fromSide) {
		return id
	}
	return basetypes.ToNodeIDWithContext(callableToNode(tn.Name, edge, lang), pc)
}

func shouldNormalizeCallableSlot(edge *basetypes.Edge, fromSide bool) bool {
	if edge == nil {
		return false
	}
	switch edge.Kind {
	case basetypes.EdgeCalls:
		return !fromSide
	case basetypes.EdgeArgOf:
		return !fromSide
	case basetypes.EdgeReturnsTo, basetypes.EdgeValueFlow:
		return fromSide
	}
	return false
}

func callableToNode(name string, edge *basetypes.Edge, lang string) basetypes.ToNode {
	receiver, method, ok := splitReceiverCallName(name)
	if !ok {
		return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: lang}
	}
	receiver = nonEmptyString(symbolReceiverType(edge), receiver)
	return basetypes.ToNode{
		NodeKind: basetypes.KindMethod,
		Name:     method,
		TypeName: normalizeCallableReceiver(receiver),
		Method:   method,
		Language: lang,
	}
}

func builtinFunctionName(name string) string {
	if _, method, ok := splitReceiverCallName(name); ok {
		return method
	}
	return strings.TrimSpace(name)
}
