package basetypes

// Parser context, workspace, import, and environment metadata keys.
// These describe the parsing environment, module/workspace identity, and import bindings.
const (
	// Module and workspace context.
	MetaModuleKind      = "module_kind"           // Module classification.
	MetaModuleName      = "module_name"           // Module name from parser context.
	MetaModuleRoot      = "module_root"           // Module root directory from parser context.
	MetaModuleLanguage  = "module_language"       // Module language from parser context.
	MetaWorkspaceRoot   = "workspace_root"        // Workspace root directory from parser context.
	MetaWorkspaceID     = "workspace_id"          // Workspace ID from parser context.
	MetaProjectID       = "project_id"            // Project ID from parser context.
	MetaScopeID         = "scope_id"              // Compact scope ID from parser context.
	MetaRepoPrefix      = "repo_prefix"           // Repository prefix from parser context.
	MetaAssemblyID      = "assembly_id"           // Canonical build assembly identity.
	MetaCompilationID   = "compilation_module_id" // Canonical compilation-module identity.
	MetaRustCrateName   = "rust_crate_name"       // Crate name selected from the Cargo target.
	MetaRustTargetID    = "rust_crate_target_id"  // Stable Cargo target identity.
	MetaRustTargetState = "rust_target_state"     // Cargo target ownership state for this file.
	MetaEcosystem       = "ecosystem"             // Package ecosystem identifier.
	MetaLanguage        = "language"              // Language identifier.
	MetaNativeLang      = "native_language"       // Native language, for example React Native method context.

	// Import bindings.
	MetaAlias           = "alias"             // Import alias; example: np.
	MetaImportLocalName = "import_local_name" // Local source name used to reference an import binding.
	MetaImportedName    = "imported_name"     // Original symbol name corresponding to an import alias.
	MetaExportedName    = "exported_name"     // Public symbol name forwarded by a re-export binding.
	MetaImportSiteID    = "import_site_id"    // Stable identity of one source import statement.
	MetaImportShadowed  = "import_shadowed"   // True when a local lexical binding hides the same-named import.
	MetaPath            = "path"              // Import path or module path; example: numpy.
	MetaImportPath      = "import_path"       // Import path.
	MetaBindingKind     = "binding_kind"      // Import binding kind.
	MetaBindingSource   = "binding_source"    // Import binding source.
	MetaBindingOrigin   = "binding_origin"    // Import binding evidence origin.
	MetaImportStartCol  = "import_start_col"  // Import source start column.

	// Symbol identity and external references.
	MetaSymbolID    = "symbol_id"    // Semantic symbol ID.
	MetaSCIPSymbol  = "scip_symbol"  // SCIP symbol.
	MetaService     = "service"      // Service name.
	MetaOperationID = "operationId"  // OpenAPI operationId.
	MetaDI          = "di"           // DI framework identifier.
	MetaAuthorEmail = "author_email" // Author email.

	// Expo / React Native context.
	MetaExpoModule = "expo_module" // Expo module name.
	MetaExpoMethod = "expo_method" // Expo method name.
)
