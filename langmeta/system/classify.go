// Package system provides the unified system-layer classification facade.
package system

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/builtin"
	"github.com/winezer0/parser/langmeta/stdlib"
	"github.com/winezer0/parser/langmeta/thirdparty"
)

// Classify returns the source layer for a symbol with its real package name.
// Builtins are selected only when no package is present; package classifiers
// retain their language-specific matching strategies.
func Classify(language, packageName, symbol string) basetypes.SystemLayer {
	language = strings.TrimSpace(language)
	packageName = strings.TrimSpace(packageName)
	symbol = strings.TrimSpace(symbol)
	if packageName == "" && symbol != "" && builtin.IsBuiltin(language, symbol) {
		return basetypes.SystemLayerBuiltin
	}
	if packageName != "" && stdlib.IsStdLib(language, packageName) {
		return basetypes.SystemLayerStdlib
	}
	if packageName != "" && thirdparty.IsCommonPackage(language, packageName) {
		return basetypes.SystemLayerCommon
	}
	return basetypes.SystemLayerNone
}
