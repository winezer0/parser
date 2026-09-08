package basetypes

// Visibility constants used as canonical values for Node.Meta[MetaVisibility].
// All language extractors should reference these constants to avoid magic strings.
const (
	VisibilityPublic            = "public"             // Publicly visible
	VisibilityPrivate           = "private"            // Privately visible
	VisibilityProtected         = "protected"          // Protected visibility
	VisibilityInternal          = "internal"           // Visible within the package or module
	VisibilityPackage           = "package"            // Package-level visibility (Go style)
	VisibilityProtectedInternal = "protected_internal" // C# protected-or-internal visibility.
	VisibilityPrivateProtected  = "private_protected"  // C# private-and-protected visibility.
)
