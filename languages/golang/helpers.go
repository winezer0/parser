package golang

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// extractReceiverName Extracts the receiver name from the Go receiver parameter list
// For example: "(s *Server)" -> "s", "(Server)" -> "" (unnamed)
func extractReceiverName(receiver string) string {
	receiver = strings.Trim(receiver, "()")
	parts := strings.Fields(receiver)
	if len(parts) < 2 {
		return ""
	}
	name := parts[0]
	if name == "" || name == "_" {
		return ""
	}
	return name
}

// extractReceiverType Extracts the type name from the Go receiver parameter list (removing the pointer prefix)
// For example: "(s *Server)" -> "Server", "(s Server)" -> "Server"
func extractReceiverType(receiver string) string {
	receiver = strings.Trim(receiver, "()")
	parts := strings.Fields(receiver)
	if len(parts) == 0 {
		return ""
	}
	typePart := parts[len(parts)-1]
	typePart = strings.TrimPrefix(typePart, "*")
	return typePart
}

// receiverIsPtr determines whether the receiver is a pointer type
// For example: "(s *Server)" -> true, "(s Server)" -> false
func receiverIsPtr(receiver string) bool {
	receiver = strings.Trim(receiver, "()")
	parts := strings.Fields(receiver)
	if len(parts) == 0 {
		return false
	}
	return strings.HasPrefix(parts[len(parts)-1], "*")
}

// extractGoParamTypes traverses parameter_list AST nodes and returns
// Mapping of parameter names to their declared types
func extractGoParamTypes(paramList *sitter.Node, src []byte) map[string]string {
	if paramList == nil {
		return nil
	}
	out := map[string]string{}
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		decl := paramList.NamedChild(i)
		if decl == nil {
			continue
		}
		t := decl.Type()
		if t != "parameter_declaration" && t != "variadic_parameter_declaration" {
			continue
		}
		typeNode := decl.ChildByFieldName("type")
		if typeNode == nil {
			continue
		}
		typeName := normalizeGoParamTypeName(typeNode.Content(src))
		if typeName == "" {
			continue
		}
		for j := 0; j < int(decl.NamedChildCount()); j++ {
			c := decl.NamedChild(j)
			if c == nil || c == typeNode {
				continue
			}
			if c.Type() == "identifier" {
				name := c.Content(src)
				if name == "" || name == "_" {
					continue
				}
				out[name] = typeName
			}
		}
	}
	return out
}

// normalizeGoParamTypeName Normalizes a parameter type and preserves the package alias of the qualified type.
func normalizeGoParamTypeName(raw string) string {
	typeName := normalizeGoTypeName(raw)
	alias, name := splitGoQualifiedType(raw)
	if alias == "" || name == "" {
		return typeName
	}
	return alias + "." + name
}

// extractGoParamNames returns a collection of all parameter names declared in the parameter list
func extractGoParamNames(paramList *sitter.Node, src []byte) map[string]bool {
	if paramList == nil {
		return nil
	}
	out := map[string]bool{}
	for i := 0; i < int(paramList.NamedChildCount()); i++ {
		decl := paramList.NamedChild(i)
		if decl == nil {
			continue
		}
		if t := decl.Type(); t != "parameter_declaration" && t != "variadic_parameter_declaration" {
			continue
		}
		typeNode := decl.ChildByFieldName("type")
		for j := 0; j < int(decl.NamedChildCount()); j++ {
			c := decl.NamedChild(j)
			if c == nil || c == typeNode {
				continue
			}
			if c.Type() == "identifier" {
				out[c.Content(src)] = true
			}
		}
	}
	return out
}

// extractInterfaceMethods traverses the child nodes of the interface_type node
// and returns the names of all method_spec / method_elem entries
func extractInterfaceMethods(ifaceNode *sitter.Node, src []byte) []string {
	var methods []string
	for i := 0; i < int(ifaceNode.NamedChildCount()); i++ {
		child := ifaceNode.NamedChild(i)
		if child.Type() == "method_elem" || child.Type() == "method_spec" {
			for j := 0; j < int(child.NamedChildCount()); j++ {
				nameNode := child.NamedChild(j)
				if nameNode.Type() == "field_identifier" {
					methods = append(methods, nameNode.Content(src))
					break
				}
			}
		}
	}
	return methods
}

// extractEmbeddedInterfaceTypes traverses interface_type nodes and returns
// A list of canonicalized names for embedded interface references
func extractEmbeddedInterfaceTypes(ifaceNode *sitter.Node, src []byte) []string {
	var out []string
	var visit func(*sitter.Node)
	visit = func(n *sitter.Node) {
		if n == nil {
			return
		}
		switch n.Type() {
		case "type_identifier", "qualified_type", "generic_type":
			raw := n.Content(src)
			if alias, name := splitGoQualifiedType(raw); alias != "" && name != "" {
				out = append(out, alias+"."+name)
			} else if target := canonicalizeGoTypeRef(raw); target != "" {
				out = append(out, target)
			}
			return
		}
		for index := 0; index < int(n.NamedChildCount()); index++ {
			visit(n.NamedChild(index))
		}
	}
	for i := 0; i < int(ifaceNode.NamedChildCount()); i++ {
		child := ifaceNode.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "type_elem":
			if alias, name := splitGoQualifiedType(child.Content(src)); alias != "" && name != "" {
				out = append(out, alias+"."+name)
				continue
			}
			for j := 0; j < int(child.NamedChildCount()); j++ {
				visit(child.NamedChild(j))
			}
		case "type_identifier", "qualified_type", "generic_type":
			visit(child)
		default:
			if child.Type() != "method_elem" {
				visit(child)
			}
		}
	}
	return out
}

// canonicalizeGoTypeRef canonicalizes Go type references for edge target resolution
func canonicalizeGoTypeRef(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = strings.TrimPrefix(s, "*")
	s = strings.TrimPrefix(s, "[]")
	if i := strings.LastIndex(s, "."); i >= 0 {
		s = s[i+1:]
	}
	if i := strings.Index(s, "["); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// isExternalGoImport determines whether the import path is an external package (non-standard library)
func isExternalGoImport(path string) bool {
	if path == "" {
		return false
	}
	first := path
	if i := strings.Index(path, "/"); i >= 0 {
		first = path[:i]
	}
	return strings.Contains(first, ".")
}

// parseLastReturnTypeForError Extract last identifier from Go return type expression
// Returns when it looks like an error type
func parseLastReturnTypeForError(result string) string {
	s := strings.TrimSpace(result)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		s = s[1 : len(s)-1]
	}
	parts := strings.Split(s, ",")
	last := strings.TrimSpace(parts[len(parts)-1])
	if last == "" {
		return ""
	}
	last = strings.TrimPrefix(last, "*")
	if i := strings.LastIndex(last, "."); i >= 0 {
		last = last[i+1:]
	}
	if i := strings.Index(last, "["); i >= 0 {
		last = last[:i]
	}
	last = strings.TrimSpace(last)
	if last == "error" {
		return "error"
	}
	if strings.HasSuffix(last, "Error") || strings.HasSuffix(last, "Err") {
		return last
	}
	return ""
}

// containsGoIotaBlock checks whether the source text of the const_declaration contains the iota identifier
func containsGoIotaBlock(text string) bool {
	if text == "" {
		return false
	}
	for i := 0; i+4 <= len(text); i++ {
		if text[i:i+4] != "iota" {
			continue
		}
		before := byte(' ')
		if i > 0 {
			before = text[i-1]
		}
		after := byte(' ')
		if i+4 < len(text) {
			after = text[i+4]
		}
		if !isGoIdentByte(before) && !isGoIdentByte(after) {
			return true
		}
	}
	return false
}

// isGoIdentByte determines whether the byte is a Go identifier character
func isGoIdentByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

// isGoBuiltinOrKeyword determines whether the name is a Go built-in identifier or keyword
func isGoBuiltinOrKeyword(name string) bool {
	switch name {
	case "true", "false", "nil", "iota",
		"break", "case", "chan", "const", "continue", "default",
		"defer", "else", "fallthrough", "for", "func", "go",
		"goto", "if", "import", "interface", "map", "package",
		"range", "return", "select", "struct", "switch", "type", "var",
		"int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64", "uintptr",
		"float32", "float64", "complex64", "complex128",
		"string", "bool", "byte", "rune", "error", "any", "comparable",
		"print", "println", "panic", "recover", "append", "cap",
		"clear", "close", "complex", "copy", "delete", "imag",
		"len", "make", "max", "min", "new", "real":
		return true
	}
	return false
}

// disambiguateID to avoid duplication by ID deduplication (standard NODE format has encoded StartLine, conflicts almost never occur)
func disambiguateID(seen map[string]bool, baseID string, _ int) (string, bool) {
	if !seen[baseID] {
		seen[baseID] = true
		return baseID, true
	}
	return "", false
}

// isGoroutineSpawn checks whether the calling expression is a goroutine startup
