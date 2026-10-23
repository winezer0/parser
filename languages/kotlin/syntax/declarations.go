// Package syntax owns Kotlin grammar navigation and declaration-name interpretation.
package syntax

import (
	"strings"

	"github.com/winezer0/parser/tsitter"
)

// Child returns the first direct grammar child of the requested type.
func Child(node *tsitter.Node, kind string) *tsitter.Node {
	if node == nil {
		return nil
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		if c := node.Child(i); c != nil && c.Type() == kind {
			return c
		}
	}
	return nil
}

// ContainerName preserves the enclosing class identity for companion declarations.
func ContainerName(node *tsitter.Node, source []byte) string {
	if node == nil {
		return ""
	}
	if IsCompanionObject(node, source) {
		if owner := EnclosingType(node); owner != nil {
			return ContainerName(owner, source)
		}
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		c := node.Child(i)
		if c != nil && (c.Type() == "type_identifier" || c.Type() == "simple_identifier") {
			return strings.TrimSpace(c.Content(source))
		}
	}
	return ""
}

// EnclosingType returns the closest enclosing class declaration.
func EnclosingType(node *tsitter.Node) *tsitter.Node {
	if node == nil {
		return nil
	}
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() == "class_declaration" {
			return parent
		}
	}
	return nil
}

// IsCompanionObject recognizes both grammar representations of a companion object.
func IsCompanionObject(node *tsitter.Node, _ []byte) bool {
	if node == nil {
		return false
	}
	if node.Type() == "companion_object" {
		return true
	}
	return node.Type() == "object_declaration" && Child(node, "companion") != nil
}

// ObjectName extracts an object's source name independently of its enclosing class identity.
func ObjectName(node *tsitter.Node, source []byte) string {
	if node == nil || node.Type() != "object_declaration" && node.Type() != "companion_object" {
		return ""
	}
	text := strings.TrimSpace(node.Content(source))
	text = strings.TrimPrefix(text, "companion object")
	text = strings.TrimSpace(strings.TrimPrefix(text, "object"))
	for _, separator := range []string{"{", ":", "\n"} {
		if at := strings.Index(text, separator); at >= 0 {
			text = text[:at]
		}
	}
	return strings.TrimSpace(text)
}
