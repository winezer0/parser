package c_lang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// cFunctionVisibility maps file-scope static declarations to private visibility.
func cFunctionVisibility(node *sitter.Node, src []byte) string {
	if node == nil {
		return basetypes.VisibilityPublic
	}
	header := node.Content(src)
	if index := strings.Index(header, "("); index >= 0 {
		header = header[:index]
	}
	for _, token := range strings.Fields(header) {
		if token == "static" {
			return basetypes.VisibilityPrivate
		}
	}
	return basetypes.VisibilityPublic
}
