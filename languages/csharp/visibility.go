package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// csharpMemberVisibility derives the default visibility from the declaration container.
func csharpMemberVisibility(node, container *sitter.Node, src []byte) string {
	defaultVisibility := basetypes.VisibilityPrivate
	if container != nil && container.Type() == "interface_declaration" {
		defaultVisibility = basetypes.VisibilityPublic
	}
	return csharpVisibility(node, src, defaultVisibility)
}

// csharpVisibility normalizes simple and compound C# access modifiers.
func csharpVisibility(node *sitter.Node, src []byte, defaultVisibility string) string {
	if node == nil {
		return defaultVisibility
	}
	header := declarationHeader(node.Content(src))
	if containsModifier(header, basetypes.VisibilityProtected) && containsModifier(header, basetypes.VisibilityInternal) {
		return basetypes.VisibilityProtectedInternal
	}
	if containsModifier(header, basetypes.VisibilityPrivate) && containsModifier(header, basetypes.VisibilityProtected) {
		return basetypes.VisibilityPrivateProtected
	}
	for _, visibility := range []string{basetypes.VisibilityPublic, basetypes.VisibilityPrivate, basetypes.VisibilityProtected, basetypes.VisibilityInternal} {
		if containsModifier(header, visibility) {
			return visibility
		}
	}
	return defaultVisibility
}

// declarationHeader returns the modifier-bearing declaration prefix.
func declarationHeader(content string) string {
	if index := strings.IndexAny(content, "{;"); index >= 0 {
		return content[:index]
	}
	return content
}

// containsModifier reports whether a declaration header contains a modifier.
func containsModifier(header, modifier string) bool {
	for _, field := range strings.FieldsFunc(header, func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') && r != '_'
	}) {
		if field == modifier {
			return true
		}
	}
	return false
}
