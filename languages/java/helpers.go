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

type javaCallReceiverContext struct {
	src          []byte
	tenv         typeEnv
	result       *basetypes.ExtractionResult
	declarations map[uintptr][]*sitter.Node
	owners       map[uintptr]string
}

func (h *JavaHandler) resolveJavaCallReceiverType(receiver string, callNode *sitter.Node, context javaCallReceiverContext) (string, string) {
	if callNode != nil {
		if object := callNode.ChildByFieldName("object"); object != nil && (object.Type() == "field_access" || object.Type() == "method_invocation") {
			chainType := javaChainedReceiverType(object, context.src, h.buildJavaFieldInfoIndex(context.result), func(base string) string {
				if base == "this" && context.result.FileFactIndex != nil {
					for parent := callNode.Parent(); parent != nil; parent = parent.Parent() {
						if isJavaFunctionDeclaration(parent) {
							return context.result.FileFactIndex.Receiver(context.owners[parent.Id()])
						}
					}
				}
				if t, found := javaScopedLocalType(callNode, base, context.src, context.declarations); found {
					return t
				}
				if t, found := javaScopedParameterType(callNode, base, context.src, context.owners, context.result); found {
					return t
				}
				return javaEnclosingFieldType(callNode, base, context.src)
			})
			if chainType != "" {
				return chainType, basetypes.ReceiverEvidenceTyped
			}
			if object.Type() == "method_invocation" {
				if chainType := callsutils.ResolveChainType(receiver, context.tenv, context.result); chainType != "" {
					return chainType, basetypes.ReceiverEvidenceNone
				}
				return javaReceiverRootType(receiver), basetypes.ReceiverEvidenceExplicit
			}
			return "", basetypes.ReceiverEvidenceNone
		}
	}
	if recvType, found := javaScopedLocalType(callNode, receiver, context.src, context.declarations); found {
		return recvType, basetypes.ReceiverEvidenceTyped
	}
	if recvType, found := javaScopedParameterType(callNode, receiver, context.src, context.owners, context.result); found {
		return recvType, basetypes.ReceiverEvidenceTyped
	}
	if recvType := javaEnclosingFieldType(callNode, receiver, context.src); recvType != "" {
		return recvType, basetypes.ReceiverEvidenceTyped
	}
	if recvType, ok := context.tenv[receiver]; ok {
		return recvType, basetypes.ReceiverEvidenceTyped
	}
	if recvType := javaCallParameterType(receiver, callNode, context.src); recvType != "" {
		return recvType, basetypes.ReceiverEvidenceTyped
	}
	if strings.Contains(receiver, ".") || strings.Contains(receiver, "(") {
		if chainType := callsutils.ResolveChainType(receiver, context.tenv, context.result); chainType != "" {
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
	// Tree-sitter may attach comments as extras rather than sibling nodes.
	prev := node.PrevSibling()
	if prev != nil && prev.Type() == "comment" && strings.HasPrefix(prev.Content(src), "/**") {
		return prev.Content(src)
	}
	start := int(node.StartByte())
	if start <= 0 || start > len(src) {
		return ""
	}
	prefix := strings.TrimSpace(string(src[:start]))
	if !strings.HasSuffix(prefix, "*/") {
		return ""
	}
	open := strings.LastIndex(prefix, "/**")
	if open >= 0 && !strings.Contains(prefix[open+3:len(prefix)-2], "*/") {
		return prefix[open:]
	}
	return ""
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
