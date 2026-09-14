package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/callsutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// --- Helper functions ---

// findEnclosingJavaContainer finds the nearest enclosing container (class/interface/enum)
func findEnclosingJavaContainer(node *sitter.Node, containerType string) *sitter.Node {
	if node == nil {
		return nil
	}
	for p := node.Parent(); p != nil; p = p.Parent() {
		if p.Type() == containerType {
			return p
		}
	}
	return nil
}

// findEnclosingJavaContainerAny finds the nearest enclosing container matching any type
func findEnclosingJavaContainerAny(n *sitter.Node, types ...string) *sitter.Node {
	if n == nil {
		return nil
	}
	for p := n.Parent(); p != nil; p = p.Parent() {
		pt := p.Type()
		for _, t := range types {
			if pt == t {
				return p
			}
		}
	}
	return nil
}

// javaIdentifierName gets the name field content of a node
func javaIdentifierName(declNode *sitter.Node, src []byte) string {
	if declNode == nil {
		return ""
	}
	nameNode := declNode.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return nameNode.Content(src)
}

// normalizeJavaTypeName normalizes Java type names by removing generics and array markers
func normalizeJavaTypeName(t string) string {
	t = strings.TrimSpace(t)
	// Remove array suffix
	t = strings.TrimSuffix(t, "[]")
	// Remove generics
	if idx := strings.Index(t, "<"); idx > 0 {
		t = t[:idx]
	}
	// Skip Java primitive types and common non-class types
	switch t {
	case "int", "long", "short", "byte", "float", "double", "boolean", "char", "void", "var", "String":
		return ""
	}
	if t == "" || (t[0] >= 'a' && t[0] <= 'z') {
		return "" // Skip lowercase type names (primitives)
	}
	return t
}

func (h *JavaHandler) resolveJavaCallReceiverType(receiver string, callNode *sitter.Node, src []byte, tenv typeEnv, result *basetypes.ExtractionResult) (string, string) {
	if recvType, ok := tenv[receiver]; ok {
		return recvType, basetypes.ReceiverEvidenceTyped
	}
	if recvType := javaCallParameterType(receiver, callNode, src); recvType != "" {
		return recvType, basetypes.ReceiverEvidenceTyped
	}
	if strings.Contains(receiver, ".") || strings.Contains(receiver, "(") {
		if chainType := callsutils.ResolveChainType(receiver, tenv, result); chainType != "" {
			return chainType, basetypes.ReceiverEvidenceNone
		}
	}
	return javaReceiverRootType(receiver), basetypes.ReceiverEvidenceExplicit
}

// javaCallParameterType resolves a receiver from the enclosing method signature.
func javaCallParameterType(receiver string, callNode *sitter.Node, src []byte) string {
	for node := callNode; node != nil; node = node.Parent() {
		if node.Type() != "method_declaration" && node.Type() != "constructor_declaration" {
			continue
		}
		params := javaFormalParameters(node)
		if params == nil {
			return ""
		}
		for i := 0; i < int(params.NamedChildCount()); i++ {
			param := params.NamedChild(i)
			if param == nil || (param.Type() != "formal_parameter" && param.Type() != "spread_parameter") {
				continue
			}
			if javaParamName(param, src) == receiver {
				return javaParamTypeName(param, src)
			}
		}
		return ""
	}
	return ""
}

func javaReceiverRootType(receiver string) string {
	receiver = strings.TrimSpace(receiver)
	if receiver == "" {
		return ""
	}
	if strings.HasPrefix(receiver, "new ") {
		return javaNewReceiverType(receiver)
	}
	if idx := strings.Index(receiver, "."); idx >= 0 {
		receiver = receiver[:idx]
	}
	return normalizeJavaTypeName(receiver)
}

func javaNewReceiverType(receiver string) string {
	receiver = strings.TrimSpace(strings.TrimPrefix(receiver, "new "))
	if idx := strings.Index(receiver, "("); idx >= 0 {
		receiver = receiver[:idx]
	}
	return normalizeJavaTypeName(receiver)
}

// javaParamsSource gets the source text of method or constructor parameters
func javaParamsSource(methodNode *sitter.Node, src []byte) string {
	if methodNode == nil {
		return ""
	}
	for i := 0; i < int(methodNode.NamedChildCount()); i++ {
		c := methodNode.NamedChild(i)
		if c != nil && c.Type() == "formal_parameters" {
			return c.Content(src)
		}
	}
	return ""
}

// extractJavaVisibility extracts Java access modifiers
func extractJavaVisibility(node *sitter.Node, src []byte) string {
	if node == nil {
		return "package"
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		c := node.Child(i)
		if c == nil || c.Type() != "modifiers" {
			continue
		}
		for j := 0; j < int(c.ChildCount()); j++ {
			tok := c.Child(j)
			if tok == nil {
				continue
			}
			switch tok.Type() {
			case "public":
				return "public"
			case "private":
				return "private"
			case "protected":
				return "protected"
			}
		}
	}
	return "package"
}

// extractJavaDoc extracts Java documentation comments
func extractJavaDoc(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	// Check if the previous sibling node is a comment
	prev := node.PrevSibling()
	if prev != nil && prev.Type() == "comment" {
		return prev.Content(src)
	}
	return ""
}

// isJavaPrimitive checks if a type is a Java primitive type
func isJavaPrimitive(t string) bool {
	switch t {
	case "int", "long", "short", "byte", "float", "double", "boolean", "char", "void":
		return true
	}
	return false
}

// canonicalizeJavaTypeRef normalizes a Java type reference
func canonicalizeJavaTypeRef(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	// Remove generic parameters
	if idx := strings.Index(raw, "<"); idx > 0 {
		raw = raw[:idx]
	}
	// Remove array markers
	raw = strings.TrimSuffix(raw, "[]")
	// Extract simple class name (remove package prefix)
	if idx := strings.LastIndex(raw, "."); idx > 0 {
		raw = raw[idx+1:]
	}
	return raw
}

// toLowerableSet creates a string set with optional lowercase conversion
func toLowerableSet(in []string, lower bool) map[string]bool {
	if len(in) == 0 {
		return nil
	}
	m := make(map[string]bool, len(in))
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			if lower {
				s = strings.ToLower(s)
			}
			m[s] = true
		}
	}
	if len(m) == 0 {
		return nil
	}
	return m
}

// buildFuncRanges builds the shared function range index.
func buildFuncRanges(result *basetypes.ExtractionResult) *funcRange {
	return basetypes.BuildFuncRangeIndex(result)
}

// findEnclosingFunc finds the function containing the given line number.
func findEnclosingFunc(ranges *funcRange, line int) string {
	if ranges == nil {
		return ""
	}
	return ranges.FindEnclosingFunc(line)
}

func stampScopePkg(result *basetypes.ExtractionResult, pkg string) {
	if pkg == "" {
		return
	}
	for _, n := range result.Nodes {
		if n == nil {
			continue
		}
		switch n.Kind {
		case basetypes.KindType, basetypes.KindInterface, basetypes.KindMethod, basetypes.KindField,
			basetypes.KindConstant, basetypes.KindVariable, basetypes.KindEnumMember:
			if n.Meta == nil {
				n.Meta = map[string]any{}
			}
			n.Meta[basetypes.MetaScopePkg] = pkg
		}
	}
}

func collectJavaImportMap(root *sitter.Node, src []byte) map[string]string {
	imports := make(map[string]string)
	for i := 0; i < int(root.NamedChildCount()); i++ {
		c := root.NamedChild(i)
		if c == nil || c.Type() != "import_declaration" {
			continue
		}
		for j := 0; j < int(c.NamedChildCount()); j++ {
			id := c.NamedChild(j)
			if id == nil {
				continue
			}
			if id.Type() == "scoped_identifier" {
				fullPath := strings.TrimSpace(id.Content(src))
				parts := strings.Split(fullPath, ".")
				if len(parts) > 0 {
					simpleName := parts[len(parts)-1]
					if simpleName != "*" {
						imports[simpleName] = fullPath
					}
				}
			}
		}
	}
	return imports
}
