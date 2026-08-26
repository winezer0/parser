package basetypes

// Infrastructure, import, configuration, and dependency injection metadata keys.
const (
	// Import and configuration metadata.
	MetaImportType   = "import_type"   // Import style such as C include style.
	MetaIncludeKind  = "include_kind"  // Include kind such as C include.
	MetaUsesCGO      = "uses_cgo"      // Whether CGO is used.
	MetaPragmas      = "pragmas"       // List of Go compiler directives.
	MetaHostLanguage = "host_language" // Host language such as a Databricks notebook host.
	MetaStdImport    = "stdimport"     // Standard library import path.
	MetaReplace      = "replace"       // Dependency replacement target.
	MetaReplacedPath = "replaced_path" // Replaced module path.

	// Dependency injection and framework metadata.
	MetaDIToken     = "di_token"     // Dependency injection token.
	MetaProvidesFor = "provides_for" // Service consumer that this provider serves in DI.
	MetaProvider    = "provider"     // Provider marker, for example config or flags.
	MetaOwnerObject = "owner_object" // Host object name such as a Kotlin companion object.
	MetaRecvField   = "recv_field"   // Receiver field name.
	MetaRecvSelf    = "recv_self"    // Receiver self marker.
	MetaFramework   = "framework"    // Framework name.

	// Context and environment metadata.
	MetaContext   = "context"   // Context marker.
	MetaNotebook  = "notebook"  // Notebook marker.
	MetaRaw       = "raw"       // Raw-value marker.
	MetaOperation = "operation" // Generic operation type.

	// Workspace and manifest metadata.
	MetaManifest         = "manifest"          // Manifest path.
	MetaMemberDir        = "member_dir"        // Workspace member directory.
	MetaIndirect         = "indirect"          // Indirect dependency marker.
	MetaPackageWorkspace = "package_workspace" // Package workspace marker.

	// Notebook cell metadata.
	MetaExpoAsync    = "expo_async"    // Expo async method marker.
	MetaCellIndex    = "cell_index"    // Notebook cell index.
	MetaCellKind     = "cell_kind"     // Notebook cell kind.
	MetaCellLanguage = "cell_language" // Notebook cell language.

	// Builtin and external markers.
	MetaBuiltin  = "builtin"  // Built-in symbol marker.
	MetaExternal = "external" // External symbol marker.
)
