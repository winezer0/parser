package basetypes

const (
	SourceLocal   = "local"
	SourcePkg     = "pkg"
	SourceRepo    = "repo"
	SourceDep     = "dep"
	SourceStd     = "std"
	SourceImport  = "import"
	SourceMiss    = "miss"
	SourceRpc     = "rpc"
	SourceUnknown = "unknown"
	SourceInline  = "inline"
)

// IsExternalSource reports whether the source is external.
func IsExternalSource(s string) bool {
	switch s {
	case SourceDep, SourceStd, SourceRpc, SourceMiss:
		return true
	}
	return false
}

// IsStdlibSource reports whether the source is the standard library.
func IsStdlibSource(s string) bool { return s == SourceStd }

// IsKnownExternal reports whether the source is a known external source.
func IsKnownExternal(s string) bool {
	switch s {
	case SourceDep, SourceStd, SourceRpc:
		return true
	}
	return false
}

// IsTransientSource reports whether the source is transient.
func IsTransientSource(s string) bool {
	return s == SourceImport || s == SourceUnknown
}

// IsLocalRepoSource reports whether the source belongs to the local repository.
func IsLocalRepoSource(s string) bool {
	switch s {
	case SourceLocal, SourcePkg, SourceRepo:
		return true
	}
	return false
}

// NormalizeImportSource normalizes import-source metadata and defaults empty values to SourceImport.
// Unknown source values are coerced into the defined basetypes.Source* constants.
func NormalizeImportSource(source string) string {
	if source == "" {
		return SourceImport
	}
	switch source {
	case SourceLocal, SourcePkg, SourceRepo, SourceDep, SourceStd, SourceImport, SourceMiss, SourceRpc, SourceUnknown:
		return source
	}
	return SourceUnknown
}

// ApplyImportSourceMeta stores import source metadata temporarily for NodeEmitter to promote into structured fields and then clear.
func ApplyImportSourceMeta(meta map[string]any, source string) map[string]any {
	if meta == nil {
		meta = map[string]any{}
	}
	meta[MetaSource] = NormalizeImportSource(source)
	return meta
}
