package python

import (
	"github.com/winezer0/parser/tsemitter"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitPyAsyncSpawns detects await and asyncio calls in a function body and emits EdgeSpawns edges.
func (h *PyHandler) emitPyAsyncSpawns(
	ownerID string, body *sitter.Node, src []byte,
	filePath string, result *basetypes.ExtractionResult,
) {
	em := tsemitter.NewNodeEmitter(nil, filePath, "", basetypes.LanguagePython, result)
	if body == nil {
		return
	}
	walkPyNodes(body, func(n *sitter.Node) bool {
		if n == nil {
			return true
		}
		switch n.Type() {
		case "await":
			// await expr: extract the awaited call target.
			for i := 0; i < int(n.NamedChildCount()); i++ {
				child := n.NamedChild(i)
				if child == nil {
					continue
				}
				target := pyCallTargetName(child, src)
				if target == "" {
					target = child.Content(src)
				}
				if target == "" {
					continue
				}
				line := int(n.StartPoint().Row) + 1
				toNode := basetypes.ToNode{
					NodeKind: basetypes.KindType, Name: target,
					Language: basetypes.LanguagePython, IsResolved: false,
				}
				edge := em.Edge(tsemitter.EdgeSpec{From: ownerID, To: toNode, Kind: basetypes.EdgeSpawns, Line: line, Meta: map[string]any{basetypes.MetaMode: "async", basetypes.MetaTarget: target}})
				edge.ResolutionState = basetypes.ResolutionUnresolved
				edge.Origin = basetypes.OriginASTInferred
				result.AddEdge(edge)
			}
			return false // Do not descend into await children.
		case "call":
			// asyncio.gather / asyncio.create_task / asyncio.ensure_future / asyncio.run
			if isAsyncioCall(n, src) {
				target := pyCallTargetName(n, src)
				if target != "" {
					line := int(n.StartPoint().Row) + 1
					toNode := basetypes.ToNode{
						NodeKind: basetypes.KindType, Name: target,
						Language: basetypes.LanguagePython, IsResolved: false,
					}
					edge := em.Edge(tsemitter.EdgeSpec{From: ownerID, To: toNode, Kind: basetypes.EdgeSpawns, Line: line, Meta: map[string]any{basetypes.MetaMode: "async", basetypes.MetaTarget: target}})
					edge.ResolutionState = basetypes.ResolutionUnresolved
					edge.Origin = basetypes.OriginASTInferred
					result.AddEdge(edge)
				}
			}
			return true
		case "function_definition", "class_definition", "lambda":
			return false // Do not enter nested functions, classes, or lambdas.
		}
		return true
	})
}

// isAsyncioCall reports whether the call is an asyncio.* method.
func isAsyncioCall(callNode *sitter.Node, src []byte) bool {
	if callNode == nil {
		return false
	}
	fn := callNode.ChildByFieldName("function")
	if fn == nil || fn.Type() != "attribute" {
		return false
	}
	obj := fn.ChildByFieldName("object")
	if obj == nil || obj.Type() != "identifier" {
		return false
	}
	return obj.Content(src) == "asyncio"
}

// pyCallTargetName extracts the callable target name from a call node.
func pyCallTargetName(n *sitter.Node, src []byte) string {
	if n == nil {
		return ""
	}
	switch n.Type() {
	case "call":
		fn := n.ChildByFieldName("function")
		if fn != nil {
			return pyCallTargetName(fn, src)
		}
	case "identifier":
		return n.Content(src)
	case basetypes.MetaAttribute:
		return n.Content(src)
	}
	return ""
}

// walkPyNodes performs a generic pre-order traversal; returning false stops descent.
func walkPyNodes(n *sitter.Node, visit func(*sitter.Node) bool) {
	if n == nil {
		return
	}
	if !visit(n) {
		return
	}
	for i := 0; i < int(n.NamedChildCount()); i++ {
		walkPyNodes(n.NamedChild(i), visit)
	}
}

// pyResolveUnionType splits a union type (PEP-604), for example User | None -> ["User", "None"].
func pyResolveUnionType(raw string) []string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	// Split while tracking bracket depth.
	var parts []string
	depth := 0
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case '|':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	parts = append(parts, strings.TrimSpace(s[start:]))
	// Filter empty parts.
	var result []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

// canonicalizePyTypeRef normalizes a Python type reference.
// It converts Optional[X] -> X, List[X] -> X, X | None -> X, and module prefixes -> short names.
func canonicalizePyTypeRef(t string) string {
	s := strings.TrimSpace(t)
	if s == "" {
		return ""
	}
	// Remove Optional[...].
	if strings.HasPrefix(s, "Optional[") && strings.HasSuffix(s, "]") {
		s = s[len("Optional[") : len(s)-1]
	}
	// Remove None from Union[...].
	if strings.HasPrefix(s, "Union[") && strings.HasSuffix(s, "]") {
		s = s[len("Union[") : len(s)-1]
		// Use the first non-None type.
		for _, part := range pyResolveUnionType(s) {
			if part != "None" {
				s = part
				break
			}
		}
	}
	// PEP-604: X | None -> X
	if parts := pyResolveUnionType(s); len(parts) > 1 {
		for _, p := range parts {
			if p != "None" {
				s = p
				break
			}
		}
	}
	// Remove generic parameters: Foo[T] -> Foo.
	if i := strings.IndexByte(s, '['); i > 0 {
		s = s[:i]
	}
	// Remove module prefixes: pkg.Foo -> Foo.
	if i := strings.LastIndexByte(s, '.'); i >= 0 {
		s = s[i+1:]
	}
	// Remove surrounding parentheses.
	s = strings.Trim(s, "()")
	return strings.TrimSpace(s)
}

// isPyPrimitive reports whether the type name is a Python primitive type used for return filtering.
func isPyPrimitive(t string) bool {
	primitives := map[string]bool{
		"": true, "None": true, "Any": true, "Never": true,
		"object": true, "str": true, "int": true, "float": true,
		"bool": true, "bytes": true, "bytearray": true, "complex": true,
	}
	return primitives[t]
}
