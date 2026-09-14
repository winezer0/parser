package basetypes

type AccessScopeKind string
type AccessScopeOrigin string
type AccessGrantOrigin string
type AccessScopeState string

// Access-scope constants describe declaration and container reachability.
const (
	AccessScopeInvalid             = "invalid"
	AccessScopeUnrestricted        = "unrestricted"
	AccessScopeFile                = "file"
	AccessScopePackage             = "package"
	AccessScopeModule              = "module"
	AccessScopeProject             = "project"
	AccessScopeCompilationModule   = "compilation_module"
	AccessScopeAssembly            = "assembly"
	AccessScopeCrate               = "crate"
	AccessScopeDirectorySubtree    = "directory_subtree"
	AccessScopeOriginDeclaration   = "declaration"
	AccessScopeOriginContainer     = "container"
	AccessGrantOriginDeclaration   = "declaration"
	AccessGrantOriginConfiguration = "configuration"
	AccessScopeStateUnknown        = "unknown"
	AccessScopeStateParsed         = "parsed"
	AccessScopeStateComplete       = "complete"
	AccessScopeStateIncomplete     = "incomplete"
)

// Rust access-root markers are resolved to physical module paths during indexing.
const (
	AccessRootCurrentModule = "rust:current_module"
	AccessRootParentModule  = "rust:parent_module"
	AccessRootCratePrefix   = "rust:crate:"
	AccessRootCurrentPrefix = "rust:current:"
	AccessRootParentPrefix  = "rust:parent:"
)
