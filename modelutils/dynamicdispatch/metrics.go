package dynamicdispatch

import "github.com/winezer0/parser/basetypes"

// Measure counts dynamic facts without changing graph data.
func Measure(edges []*basetypes.Edge) basetypes.DynamicDispatchMetrics {
	result := basetypes.DynamicDispatchMetrics{
		EdgeCount:   len(edges),
		ByMechanism: make(map[string]int),
		ByKeyKind:   make(map[string]int),
	}
	for _, edge := range edges {
		fact := FactFromEdge(edge)
		if !fact.IsDynamic() {
			continue
		}
		result.DynamicEdgeCount++
		result.ByMechanism[string(fact.Mechanism)]++
		result.ByKeyKind[string(fact.KeyKind)]++
		if fact.KeyKind == basetypes.DynamicKeyUnknown {
			result.UnknownKeyCount++
		}
	}
	return result
}
