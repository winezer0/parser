package basetypes

// SystemLayer identifies the source layer of a system-provided symbol.
type SystemLayer string

const (
	SystemLayerNone    SystemLayer = ""
	SystemLayerBuiltin SystemLayer = "builtin"
	SystemLayerStdlib  SystemLayer = "stdlib"
	SystemLayerCommon  SystemLayer = "common"
)
