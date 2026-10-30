package basetypes

// Binding gaps expose syntax relationships that need independent executable or decomposition facts.
const (
	SourceGapComponentCalls     = "destructuring_requires_component_calls"
	SourceGapStructuredBinding  = "structured_binding_requires_decomposition_facts"
	SourceGapSequenceProjection = "sequence_projection_requires_fixed_shape"
)
