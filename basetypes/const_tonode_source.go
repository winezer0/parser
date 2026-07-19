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

// IsExternalSource 判断是否为外部来源。
func IsExternalSource(s string) bool {
	switch s {
	case SourceDep, SourceStd, SourceRpc, SourceMiss:
		return true
	}
	return false
}

// IsStdlibSource 判断是否为标准库来源。
func IsStdlibSource(s string) bool { return s == SourceStd }

// IsKnownExternal 判断是否为已知外部来源。
func IsKnownExternal(s string) bool {
	switch s {
	case SourceDep, SourceStd, SourceRpc:
		return true
	}
	return false
}

// IsTransientSource 判断是否为过渡态来源。
func IsTransientSource(s string) bool {
	return s == SourceImport || s == SourceUnknown
}

// IsLocalRepoSource 判断是否为本地仓库来源。
func IsLocalRepoSource(s string) bool {
	switch s {
	case SourceLocal, SourcePkg, SourceRepo:
		return true
	}
	return false
}

// NormalizeImportSource ??? import ????????????? SourceImport?
// ?? source ??????????????? basetypes.Source* ?????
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

// ApplyImportSourceMeta ? import ????????????? is_external ???
// ?? meta ????source ???? SourceImport ?????????????
func ApplyImportSourceMeta(meta map[string]any, source string) map[string]any {
	if meta == nil {
		meta = map[string]any{}
	}
	source = NormalizeImportSource(source)
	meta[MetaSource] = source
	meta[MetaIsExternal] = IsExternalSource(source)
	return meta
}
