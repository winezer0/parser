package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// cppFunctionVisibility maps file-scope static declarations to private visibility.
func cppFunctionVisibility(node *sitter.Node, src []byte) string {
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

// cppMemberVisibility resolves the nearest effective class access specifier.
func cppMemberVisibility(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	body := node.Parent()
	for body != nil && body.Type() != "field_declaration_list" {
		body = body.Parent()
	}
	if body == nil {
		return ""
	}
	visibility := basetypes.VisibilityPrivate
	if owner := body.Parent(); owner != nil && owner.Type() == "struct_specifier" {
		visibility = basetypes.VisibilityPublic
	}
	for index := 0; index < int(body.NamedChildCount()); index++ {
		child := body.NamedChild(index)
		if child == nil || child.StartByte() >= node.StartByte() {
			break
		}
		if child.Type() != "access_specifier" {
			continue
		}
		switch strings.Trim(strings.TrimSpace(child.Content(src)), ":") {
		case basetypes.VisibilityPublic:
			visibility = basetypes.VisibilityPublic
		case basetypes.VisibilityPrivate:
			visibility = basetypes.VisibilityPrivate
		case basetypes.VisibilityProtected:
			visibility = basetypes.VisibilityProtected
		}
	}
	return visibility
}
