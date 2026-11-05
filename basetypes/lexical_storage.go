package basetypes

// HasLexicalStorageBinding distinguishes occupied local storage from an unknown runtime value.
func HasLexicalStorageBinding(lookup LexicalLookup) bool {
	if lookup.Dynamic || lookup.Binding.Declaration.Line <= 0 || lookup.Binding.Declaration.Column <= 0 {
		return false
	}
	if lookup.Binding.Kind != LexicalVariable && lookup.Binding.Kind != LexicalParameter {
		return false
	}
	return lookup.State == LexicalBound || lookup.State == LexicalUninitialized || lookup.State == LexicalUnknown
}
