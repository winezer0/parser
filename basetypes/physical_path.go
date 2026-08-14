package basetypes

import "strings"

// NormalizePhysicalPath converts a physical file path to the repository format.
func NormalizePhysicalPath(filePath string) string {
	return strings.ReplaceAll(filePath, "\\", "/")
}
