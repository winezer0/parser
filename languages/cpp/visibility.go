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
	if insideCppAnonymousNamespace(node) {
		return basetypes.VisibilityPrivate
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

// insideCppAnonymousNamespace reports whether a declaration has internal namespace linkage.
func insideCppAnonymousNamespace(node *sitter.Node) bool {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() != "namespace_definition" {
			continue
		}
		if parent.ChildByFieldName("name") == nil {
			return true
		}
	}
	return false
}

// cppFriendOwners extracts type friends declared by a class or struct.
func cppFriendOwners(node *sitter.Node, src []byte) []string {
	result := make([]string, 0)
	seen := make(map[string]struct{})
	var walk func(*sitter.Node)
	walk = func(current *sitter.Node) {
		if current == nil {
			return
		}
		if !current.Equal(node) && (current.Type() == "class_specifier" || current.Type() == "struct_specifier") {
			return
		}
		if current.Type() == "friend_declaration" {
			fields := strings.FieldsFunc(current.Content(src), func(r rune) bool {
				return !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') && !(r >= '0' && r <= '9') && r != '_' && r != ':'
			})
			if len(fields) >= 3 && fields[0] == "friend" && (fields[1] == "class" || fields[1] == "struct") {
				if _, ok := seen[fields[2]]; !ok {
					seen[fields[2]] = struct{}{}
					result = append(result, fields[2])
				}
			}
			return
		}
		for index := 0; index < int(current.NamedChildCount()); index++ {
			walk(current.NamedChild(index))
		}
	}
	walk(node)
	return result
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
