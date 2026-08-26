package basetypes

// SubKind value constants used as canonical values for Node.Meta[MetaKind].
// These describe the structural subtype of a node such as struct, enum, or class.
const (
	SubKindStruct          = "struct"           // Struct type node.
	SubKindEnum            = "enum"             // Enum type node.
	SubKindClass           = "class"            // Class type node.
	SubKindTrait           = "trait"            // Trait type node.
	SubKindObject          = "object"           // Object type node such as Kotlin object declaration.
	SubKindCompanionObject = "companion_object" // Kotlin companion object.
	SubKindAnnotation      = "annotation"       // Annotation or attribute node.
	SubKindRegistration    = "registration"     // Registration node such as gRPC service registration.
)
