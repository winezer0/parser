package parserowned

import (
	"strconv"

	"github.com/winezer0/parser/basetypes"
)

func isCallContextEdge(kind basetypes.EdgeKind) bool {
	switch kind {
	case basetypes.EdgeCalls, basetypes.EdgeReturnsTo, basetypes.EdgeValueFlow, basetypes.EdgeArgOf:
		return true
	}
	return false
}

func isTypeContextEdge(kind basetypes.EdgeKind) bool {
	switch kind {
	case basetypes.EdgeTypedAs, basetypes.EdgeTypeCandidate, basetypes.EdgeReturns, basetypes.EdgeThrows,
		basetypes.EdgeExtends, basetypes.EdgeComposes, basetypes.EdgeAliases,
		basetypes.EdgeReferences, basetypes.EdgeImplements, basetypes.EdgeInstantiates:
		return true
	}
	return false
}

func edgeLine(edge *basetypes.Edge) int {
	if edge == nil {
		return 0
	}
	return edge.Line
}

func positiveOr(value, fallback int) int {
	if value > 0 {
		return value
	}
	return fallback
}

func intKey(value int) string {
	return strconv.Itoa(value)
}

func nonEmptyString(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}
