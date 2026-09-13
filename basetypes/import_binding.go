package basetypes

import (
	"fmt"
	"path"
	"strings"
)

// Import binding constants are shared by parsers, semantic enrichers, and graph stores.
const (
	ImportBindingKindPackage      = "package"
	ImportBindingKindDefault      = "default"
	ImportBindingKindNamed        = "named"
	ImportBindingKindNamespace    = "namespace"
	ImportBindingKindStaticMember = "static_member"
	ImportBindingKindInclude      = "include"
	ImportBindingKindSideEffect   = "side_effect"
	ImportBindingKindDynamic      = "dynamic"
	ImportBindingKindWildcard     = "wildcard"
	ImportBindingKindReExport     = "re_export"

	ImportBindingSourceUserConfig      = "user_config"
	ImportBindingSourceParserHeuristic = "parser_heuristic"
	ImportBindingSourceGoPackages      = "go_packages"
)

// IsImportBindingKind reports whether kind is part of the canonical binding contract.
func IsImportBindingKind(kind string) bool {
	switch kind {
	case ImportBindingKindPackage, ImportBindingKindDefault, ImportBindingKindNamed,
		ImportBindingKindNamespace, ImportBindingKindStaticMember, ImportBindingKindInclude,
		ImportBindingKindSideEffect, ImportBindingKindDynamic, ImportBindingKindWildcard,
		ImportBindingKindReExport:
		return true
	default:
		return false
	}
}

// BuildImportSiteID returns the deterministic identity of one import statement.
func BuildImportSiteID(source, filePath string, startLine, startCol int) string {
	canonicalPath := path.Clean(strings.ReplaceAll(strings.TrimSpace(filePath), "\\", "/"))
	return fmt.Sprintf("%s:%s:%d:%d", strings.TrimSpace(source), canonicalPath, startLine, startCol)
}
