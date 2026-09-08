package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// kotlinVisibility normalizes Kotlin callable visibility modifiers.
func kotlinVisibility(node *sitter.Node, src []byte) string {
	if node == nil {
		return basetypes.VisibilityPublic
	}
	header := node.Content(src)
	if index := strings.IndexAny(header, "{="); index >= 0 {
		header = header[:index]
	}
	for _, visibility := range []string{basetypes.VisibilityPrivate, basetypes.VisibilityProtected, basetypes.VisibilityInternal, basetypes.VisibilityPublic} {
		for _, field := range strings.Fields(header) {
			if strings.Trim(field, "()[],:;") == visibility {
				return visibility
			}
		}
	}
	return basetypes.VisibilityPublic
}
