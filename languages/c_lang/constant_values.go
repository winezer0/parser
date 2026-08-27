package c_lang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// cConstLiteralValue extracts a string or numeric literal value from a C const declaration.
func cConstLiteralValue(decl *tsitter.Node, src []byte) (string, bool) {
	if decl == nil {
		return "", false
	}
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		c := decl.NamedChild(i)
		if c == nil || c.Type() != "init_declarator" {
			continue
		}
		if val := c.ChildByFieldName("value"); val != nil {
			switch val.Type() {
			case "string_literal", "number_literal", "char_literal":
				return val.Content(src), true
			}
		}
	}
	return "", false
}

// cIncludeSource classifies quoted and system C includes.
func cIncludeSource(importType string) basetypes.ModuleClass {
	if importType == "quoted" {
		return basetypes.ModuleLocalProject
	}
	return basetypes.ModuleStandardLibrary
}
