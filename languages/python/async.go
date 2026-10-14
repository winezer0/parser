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
	em *tsemitter.NodeEmitter,
) {
	if body == nil {
		return
	}
	walkPyNodes(body, func(n *sitter.Node) bool {
		if n == nil {
			return true
		}
		switch n.Type() {
		case "call":
			// asyncio.gather / asyncio.create_task / asyncio.ensure_future / asyncio.run
			if isAsyncioCall(n, src) {
				args := n.ChildByFieldName("arguments")
				var target string
				if args != nil && args.NamedChildCount() > 0 {
					target = pyCallTargetName(args.NamedChild(0), src)
				}
				if target != "" {
					line := int(n.StartPoint().Row) + 1
					toNode := basetypes.ToNode{
						NodeKind: basetypes.KindFunction, Name: target,
						Language: basetypes.LanguagePython, IsResolved: false,
					}
					em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
						From: ownerID, To: toNode, Kind: basetypes.EdgeSpawns, Line: line,
						Origin: basetypes.OriginASTInferred,
						Meta:   map[string]any{basetypes.MetaMode: "async", basetypes.MetaTarget: target}, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved},
					}))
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
	return pySplitTopLevelTypes(raw, '|')
}

// pySplitTopLevelTypes separates type alternatives outside nested brackets.
func pySplitTopLevelTypes(raw string, separator byte) []string {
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
		}
		if s[i] == separator && depth == 0 {
			parts = append(parts, strings.TrimSpace(s[start:i]))
			start = i + 1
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
// It narrows Optional and single-non-None unions and shortens module prefixes.
func canonicalizePyTypeRef(t string) string {
	s := strings.TrimSpace(t)
	if s == "" {
		return ""
	}
	s = strings.TrimPrefix(s, "typing.")
	// Remove Optional[...].
	if strings.HasPrefix(s, "Optional[") && strings.HasSuffix(s, "]") {
		s = s[len("Optional[") : len(s)-1]
	}
	// Remove None from Union[...].
	if strings.HasPrefix(s, "Union[") && strings.HasSuffix(s, "]") {
		s = s[len("Union[") : len(s)-1]
		s = pySoleNonNoneType(pySplitTopLevelTypes(s, ','))
	}
	// PEP-604: X | None -> X
	if parts := pyResolveUnionType(s); len(parts) > 1 {
		s = pySoleNonNoneType(parts)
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

// pySoleNonNoneType returns a type only when exactly one non-None arm remains.
func pySoleNonNoneType(parts []string) string {
	sole := ""
	for _, part := range parts {
		if part == "None" {
			continue
		}
		if sole != "" {
			return ""
		}
		sole = part
	}
	return sole
}
