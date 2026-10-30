package basetypes

// Reference modes describe syntax permissions, never alias identity or proven runtime effects.
const (
	MetaReferenceMode  = "reference_mode"
	ReferenceReadOnly  = "read_only"
	ReferenceWriteOnly = "write_only"
	ReferenceReadWrite = "read_write"
	ReferencePointer   = "pointer"
	ReferenceUnknown   = "unknown"
)
