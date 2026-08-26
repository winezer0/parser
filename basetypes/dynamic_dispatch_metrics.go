package basetypes

// DynamicDispatchMetrics summarizes dynamic call facts emitted by one parse run.
type DynamicDispatchMetrics struct {
	EdgeCount        int            `json:"edge_count"`
	DynamicEdgeCount int            `json:"dynamic_edge_count"`
	UnknownKeyCount  int            `json:"unknown_key_count"`
	ByMechanism      map[string]int `json:"by_mechanism"`
	ByKeyKind        map[string]int `json:"by_key_kind"`
}

// MeasureDynamicDispatch counts dynamic facts without changing graph data.
func MeasureDynamicDispatch(edges []*Edge) DynamicDispatchMetrics {
	result := DynamicDispatchMetrics{
		EdgeCount:   len(edges),
		ByMechanism: make(map[string]int),
		ByKeyKind:   make(map[string]int),
	}
	for _, edge := range edges {
		fact := DynamicCallFactFromEdge(edge)
		if !fact.IsDynamic() {
			continue
		}
		result.DynamicEdgeCount++
		result.ByMechanism[string(fact.Mechanism)]++
		result.ByKeyKind[string(fact.KeyKind)]++
		if fact.KeyKind == DynamicKeyUnknown {
			result.UnknownKeyCount++
		}
	}
	return result
}
