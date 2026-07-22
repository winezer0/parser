package basetypes

// ToNodeIDWithContext applies ParserContext to a ToNode and then generates its ID.
// The to parameter is the target to encode, pc is an optional read-only parser context,
// and the function returns a context-aware node ID.
func ToNodeIDWithContext(to ToNode, pc *ParserContext) string {
	ApplyParserContextToToNode(&to, pc)
	return to.ToNodeID()
}
