package basetypes

// EdgeMutation describes one atomic set of exact removals and idempotent upserts.
type EdgeMutation struct {
	RemoveKeys  []EdgeKey
	UpsertEdges []*Edge
}
