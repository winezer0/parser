package basetypes

// EdgeReplacement describes one logical edge update by exact old identity.
type EdgeReplacement struct {
	OldKey EdgeKey
	New    *Edge
}

// EdgeMutation describes one atomic set of replacements, removals, and upserts.
// Old identities are unique across replacements and removals. Writes execute in
// replacement order followed by upsert order. Converging identities use the last
// write's attributes while retaining merged provenance channels.
type EdgeMutation struct {
	Replacements []EdgeReplacement
	RemoveKeys   []EdgeKey
	UpsertEdges  []*Edge
}

// EdgeMutationResult reports logical changes committed by one mutation.
// Removed counts independent removals and Updated counts replacements. Unique
// upsert identities are classified against the pre-mutation snapshot: existing
// identities increment Updated and absent identities increment Added.
type EdgeMutationResult struct {
	Removed int
	Added   int
	Updated int
}
