package stdlib

import "github.com/winezer0/parser/basetypes"

func init() {
	registerStdlib(basetypes.LanguageSwift, "Swift", "Foundation", "Dispatch", "XCTest")
}
