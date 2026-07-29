package basetypes

type NodeKind string

const (
	KindFile      NodeKind = "file"
	KindPackage   NodeKind = "package"
	KindFunction  NodeKind = "function"
	KindMethod    NodeKind = "method"
	KindType      NodeKind = "type"
	KindInterface NodeKind = "interface"
	KindVariable  NodeKind = "variable"
	KindImport    NodeKind = "import"
	KindContract  NodeKind = "contract"

	KindGRPC NodeKind = "grpc"

	// KindField represents a struct field, class property, or record member.
	// In other words, it covers members that can be accessed as `owner.field`.
	// Node ID convention: `<file>::<owner>.<field>`.
	// EdgeMemberOf binds the field to its owning type.
	// For backward compatibility, languages that historically classified class properties as KindVariable
	// such as TypeScript and PHP keep their existing behavior.
	// KindField is used specifically by languages such as Go, Rust, Java, and C#,
	// which previously emitted only type-reference relationships from fields.
	KindField NodeKind = "field"

	// KindBuiltin represents a language builtin, such as a builtin function, type, or constant.
	KindBuiltin NodeKind = "builtin"

	// KindConstant distinguishes constants, iota, top-level immutable bindings,
	// and language-specific constant declarations from the older KindVariable bucket.
	// Existing variable nodes are reclassified on the next indexing pass while
	// preserving their node IDs.
	KindConstant NodeKind = "constant"

	// KindEnumMember represents a single member inside an enum type.
	// Node ID convention: `<file>::<enum-type>.<member-name>`.
	// EdgeMemberOf points to the enum type that owns the member.
	KindEnumMember NodeKind = "enum_member"

	// KindMacro represents a C/C++ preprocessor macro defined with `#define`.
	// It covers both object-like macros such as `#define PI 3.14`
	// and function-like macros such as `#define SQ(x) ((x)*(x))`.
	// Node ID convention: `<file-path>::<macro-name>`.
	// Metadata `macro_kind` is `object` or `function`.
	// Function-like macros also record `params` and `replacement` in metadata.
	// EdgeDefines points to the source file that defines the macro.
	// Function-like macros also use EdgeCalls to bind symbols referenced inside
	// the replacement text so hidden call relationships can be reconstructed after expansion.
	// For example, `SQ(2)` links to the macro node, and analysis can continue through the calls inside the macro body.
	KindMacro NodeKind = "macro"
)
