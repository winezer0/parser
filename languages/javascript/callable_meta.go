package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// stampJSDeclarationMeta records normalized JavaScript callable attributes.
func stampJSDeclarationMeta(node *sitter.Node, src []byte, shape *jsFunctionShape, member bool, name string) {
	if shape.Meta == nil {
		shape.Meta = make(map[string]any)
	}
	if member {
		visibility := basetypes.VisibilityPublic
		if strings.HasPrefix(name, "#") {
			visibility = basetypes.VisibilityPrivate
		}
		shape.Meta[basetypes.MetaVisibility] = visibility
		header := node.Content(src)
		if index := strings.IndexAny(header, "({="); index >= 0 {
			header = header[:index]
		}
		for _, token := range strings.Fields(header) {
			if token == "static" {
				shape.Meta[basetypes.MetaIsStatic] = true
				break
			}
		}
	}
	if jsIsExported(node) {
		shape.Meta[basetypes.MetaIsExported] = true
		shape.Meta[basetypes.MetaVisibility] = basetypes.VisibilityPublic
	} else if !member {
		shape.Meta[basetypes.MetaIsExported] = false
	}
}

// jsIsExported reports whether a declaration is directly wrapped by an export statement.
func jsIsExported(node *sitter.Node) bool {
	for current := node; current != nil; current = current.Parent() {
		if current.Type() == "export_statement" {
			return true
		}
		if current.Type() == "program" {
			return false
		}
	}
	return false
}
