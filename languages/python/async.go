package python

import (
	"github.com/winezer0/parser/tsemitter"
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// reportPyAsyncScheduling records an unsupported library scheduling boundary without inventing its target.
// Native await facts remain attached to actual Calls by the shared emitter.
func (h *PyHandler) reportPyAsyncScheduling(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	walkPyNodes(body, func(n *sitter.Node) bool {
		switch n.Type() {
		case "function_definition", "class_definition", "lambda":
			return false
		case "call":
			fn := n.ChildByFieldName("function")
			if fn == nil || fn.Type() != "attribute" {
				return true
			}
			object, attribute := fn.ChildByFieldName("object"), fn.ChildByFieldName("attribute")
			if object == nil || attribute == nil || object.Content(src) != "asyncio" {
				return true
			}
			switch attribute.Content(src) {
			case "create_task", "ensure_future", "gather", "run":
				em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{
					Code:    basetypes.DiagnosticAsyncExecutionUnproven,
					Message: "Library scheduling requires proven import, callable and task identity; original call facts are retained",
					NodeID:  ownerID, FilePath: em.FilePath,
					Line: int(n.StartPoint().Row) + 1, Column: basetypes.SourceColumnFromTreeSitterColumn(n.StartPoint().Column),
				})
				em.Result.Quality.SetOverallStatus(basetypes.StageStatusPartial)
			}
		}
		return true
	})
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
