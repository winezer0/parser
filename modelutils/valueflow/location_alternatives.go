package valueflow

// LocationWithAlternatives owns a bounded, deterministic set of possible reference targets.
// No alias relation is installed between the allocations. Callers retain the original
// binding identity for operation evidence while reads and weak writes use actual targets.
func (state *State) LocationWithAlternatives(location Location, targets []ObjectReference) Location {
	location.Alternatives = state.boundedReferences(targets)
	return location
}

// boundedReferences applies the same value budget to reference selection and stored pointers.
func (state *State) boundedReferences(targets []ObjectReference) []ObjectReference {
	targets = uniqueObjectReferences(targets)
	if len(targets) > state.limits.MaxValues {
		state.truncated = true
		targets = targets[:state.limits.MaxValues]
	}
	return targets
}

// alternativeLocations resolves one operation without mutating the candidate set or target objects.
func (state *State) alternativeLocations(location Location) []Location {
	if len(location.Alternatives) == 0 {
		return []Location{location}
	}
	targets := state.boundedReferences(location.Alternatives)
	locations := make([]Location, 0, len(targets))
	for _, target := range targets {
		resolved := location
		resolved.ObjectID, resolved.AliasGroup = target.ObjectID, target.AliasGroup
		resolved.Candidate = location.Candidate || target.Candidate || len(targets) > 1
		resolved.Alternatives = nil
		locations = append(locations, resolved)
	}
	return locations
}
