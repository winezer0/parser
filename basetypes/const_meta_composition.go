package basetypes

// Composition metadata keys and values distinguish structural composition from
// language-specific method promotion.
const (
	MetaCompositionKind = "composition_kind" // Composition relation classification.
	MetaPromotesMethods = "promotes_methods" // Whether the relation contributes to a method set.
	MetaEmbeddedPointer = "embedded_pointer" // Whether the embedded relation uses a pointer type.

	CompositionKindEmbedded = "embedded" // An anonymous embedded type relation.

	ResolverReasonCompositionTargetUnresolved = "composition_target_unresolved"
	ResolverReasonCompositionTargetAmbiguous  = "composition_target_ambiguous"
)
