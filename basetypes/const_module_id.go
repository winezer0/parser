package basetypes

import "strings"

// Standard library module path and classification constants.
const (
	// ModulePathStdlib is the canonical path marker for the Go standard library module.
	ModulePathStdlib = "stdlib"
	// ModuleKindStdlib is the module kind label for the standard library.
	ModuleKindStdlib = "stdlib"
	// ModuleKindMain is the module kind label for the main module.
	ModuleKindMain = "main"
	// ModuleKindModuleCache is the module kind label for externally cached modules.
	ModuleKindModuleCache = "module_cache"
	// ModuleKindUnknown is the module kind label for unknown modules.
	ModuleKindUnknown = "unknown"
)

// ShortModuleName extracts the last effective segment from a module path for the node Name field.
// It automatically strips a trailing major-version suffix like vN, for example github.com/foo/bar/v2 becomes bar.
func ShortModuleName(path string) string {
	if path == "" {
		return ""
	}
	parts := strings.Split(path, "/")
	last := parts[len(parts)-1]
	if IsMajorVersionSegment(last) && len(parts) >= 2 {
		return parts[len(parts)-2]
	}
	return last
}

// IsMajorVersionSegment reports whether a string is a Go module major-version suffix in v+digits form.
// The first character must be v, and all remaining characters must be digits, such as v1, v2, or v10.
func IsMajorVersionSegment(s string) bool {
	if len(s) < 2 || s[0] != 'v' {
		return false
	}
	for i := 1; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
