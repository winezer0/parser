package basetypes

// RelationLayer identifies the semantic layer of an edge for query purposes.
// It is not serialized and does not replace EdgeKind or RelationFamily.
type RelationLayer string

const (
	RelationLayerFact     RelationLayer = "fact"
	RelationLayerContract RelationLayer = "contract"
)

// EdgeKindLayer returns the semantic layer for an edge kind.
// All known non-binding edges are facts; only contract bindings are contract-layer edges.
func EdgeKindLayer(kind EdgeKind) RelationLayer {
	if EdgeKindFamily(kind) == "" {
		return ""
	}
	switch kind {
	case EdgeProvides, EdgeConsumes, EdgeMatches:
		return RelationLayerContract
	default:
		return RelationLayerFact
	}
}

// KnownRelationLayers returns supported query layer selectors in stable order.
func KnownRelationLayers() []RelationLayer {
	return []RelationLayer{RelationLayerFact, RelationLayerContract}
}

// IsKnownRelationLayer reports whether layer is a supported selector value.
func IsKnownRelationLayer(layer RelationLayer) bool {
	switch layer {
	case RelationLayerFact, RelationLayerContract:
		return true
	default:
		return false
	}
}

// EdgeKindsForLayers expands layer selectors to atomic edge kinds.
func EdgeKindsForLayers(layers []RelationLayer) []EdgeKind {
	if len(layers) == 0 {
		return nil
	}
	selected := make(map[RelationLayer]struct{}, len(layers))
	for _, layer := range layers {
		selected[layer] = struct{}{}
	}
	result := make([]EdgeKind, 0)
	for _, kind := range KnownEdgeKinds() {
		if _, ok := selected[EdgeKindLayer(kind)]; ok {
			result = append(result, kind)
		}
	}
	return result
}
