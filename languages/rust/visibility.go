package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// rustVisibility normalizes public, crate, and private Rust visibility.
func rustVisibility(node *sitter.Node, src []byte) string {
	if node == nil {
		return basetypes.VisibilityPrivate
	}
	header := node.Content(src)
	if index := strings.Index(header, "fn"); index >= 0 {
		header = header[:index]
	}
	for _, token := range strings.Fields(header) {
		if token == "pub" {
			return basetypes.VisibilityPublic
		}
		if strings.HasPrefix(token, "pub(crate)") {
			return basetypes.VisibilityInternal
		}
	}
	return basetypes.VisibilityPrivate
}
