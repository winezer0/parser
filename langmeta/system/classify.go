// Package system provides the unified system-layer classification facade.
package system

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
	"github.com/winezer0/parser/langmeta/thirdparty"
)

// ClassifyPackage classifies a non-empty package without attributing a symbol.
func ClassifyPackage(language, packageName string) basetypes.SystemLayer {
	language = strings.TrimSpace(language)
	packageName = strings.TrimSpace(packageName)
	if packageName != "" && stdlib.IsStdLib(language, packageName) {
		return basetypes.SystemLayerStdlib
	}
	if packageName != "" && thirdparty.IsCommonPackage(language, packageName) {
		return basetypes.SystemLayerCommon
	}
	return basetypes.SystemLayerNone
}
