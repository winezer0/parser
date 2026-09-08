package basetypes

// Access-scope constants describe declaration and container reachability.
const (
	AccessScopeInvalid              = "invalid"
	AccessBoundaryOriginDeclaration = "declaration"
	AccessBoundaryOriginContainer   = "container"
	AccessScopeUnrestricted         = "unrestricted"
	AccessScopeFile                 = "file"
	AccessScopePackage              = "package"
	AccessScopeModule               = "module"
	AccessScopeProject              = "project"
	AccessScopeCompilationModule    = "compilation_module"
	AccessScopeAssembly             = "assembly"
	AccessScopeCrate                = "crate"
	AccessScopeDirectorySubtree     = "directory_subtree"
)

// Rust access-root markers are resolved to physical module paths during indexing.
const (
	AccessRootCurrentModule = "rust:current_module"
	AccessRootParentModule  = "rust:parent_module"
	AccessRootCratePrefix   = "rust:crate:"
	AccessRootCurrentPrefix = "rust:current:"
	AccessRootParentPrefix  = "rust:parent:"
)
