package basetypes

// Analysis, history, ownership, and cross-repository edge kinds.
const (
	// EdgeOwns links a team to the files or directories it owns, based on CODEOWNERS data.
	// Directory-level ownership is automatically expanded into per-file relations.
	EdgeOwns EdgeKind = "owns"

	// EdgeAuthored links a person or team to the code node they last modified.
	// Edge metadata includes the commit hash and timestamp.
	// Person nodes use KindTeam and are marked as person via metadata MetaKind.
	EdgeAuthored EdgeKind = "authored"

	// EdgeAliases links a type alias to its original base type.
	// It is different from EdgeExtends, which represents new types or inheritance.
	// Tools can use this distinction to calculate impact precisely.
	EdgeAliases EdgeKind = "aliases"

	// EdgeComposes links a type to other types it embeds, composes, or mixes in.
	// Examples include Go struct embedding, Rust trait constraints, and Python multiple inheritance.
	// Its semantics are independent from EdgeExtends, which represents new-type definitions, class inheritance, or interface extension.
	EdgeComposes EdgeKind = "composes"

	// EdgeLicensedAs links a file to its corresponding SPDX open-source license.
	// It first reads license markers from the file header and otherwise falls back to the repository root LICENSE declaration.
	EdgeLicensedAs EdgeKind = "licensed_as"
)
