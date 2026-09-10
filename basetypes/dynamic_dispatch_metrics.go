package basetypes

// DynamicDispatchMetrics summarizes dynamic call facts emitted by one parse run.
type DynamicDispatchMetrics struct {
	EdgeCount        int            `json:"edge_count"`
	DynamicEdgeCount int            `json:"dynamic_edge_count"`
	UnknownKeyCount  int            `json:"unknown_key_count"`
	ByMechanism      map[string]int `json:"by_mechanism"`
	ByKeyKind        map[string]int `json:"by_key_kind"`
}
