package typescript

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// tsTypeParams reads the type_parameters child of a declaration node,
// returns a {name, bound, default} map for each generic parameter
func tsTypeParams(decl *sitter.Node, src []byte) []map[string]string {
	if decl == nil {
		return nil
	}
	tps := decl.ChildByFieldName("type_parameters")
	if tps == nil {
		return nil
	}
	var out []map[string]string
	for i := 0; i < int(tps.NamedChildCount()); i++ {
		tp := tps.NamedChild(i)
		if tp == nil || tp.Type() != "type_parameter" {
			continue
		}
		entry := map[string]string{}
		if n := tp.ChildByFieldName("name"); n != nil {
			entry["name"] = n.Content(src)
		}
		for j := 0; j < int(tp.ChildCount()); j++ {
			c := tp.Child(j)
			if c == nil {
				continue
			}
			switch c.Type() {
			case "constraint":
				txt := strings.TrimSpace(c.Content(src))
				txt = strings.TrimPrefix(txt, "extends")
				entry["bound"] = strings.TrimSpace(txt)
			case "default_type":
				txt := strings.TrimSpace(c.Content(src))
				txt = strings.TrimPrefix(txt, "=")
				entry["default"] = strings.TrimSpace(txt)
			}
		}
		if entry["name"] != "" {
			out = append(out, entry)
		}
	}
	return out
}

// tsParamsList returns the parameters child node of a function/method/arrow node
func tsParamsList(decl *sitter.Node) *sitter.Node {
	if decl == nil {
		return nil
	}
	if p := decl.ChildByFieldName("parameters"); p != nil {
		return p
	}
	for i := 0; i < int(decl.ChildCount()); i++ {
		c := decl.Child(i)
		if c != nil && (c.Type() == "formal_parameters" || c.Type() == "call_signature") {
			return c
		}
	}
	return nil
}

// tsReturnTypeRaw returns the raw return type text of a function/method (without normalization)
func tsReturnTypeRaw(decl *sitter.Node, src []byte) string {
	if decl == nil {
		return ""
	}
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		c := decl.NamedChild(i)
		if c == nil || c.Type() != "type_annotation" {
			continue
		}
		if c.NamedChildCount() > 0 {
			tn := c.NamedChild(0)
			if tn != nil {
				return strings.TrimSpace(tn.Content(src))
			}
		}
	}
	return ""
}

// tsParamTypeRaw returns the raw type annotation text of a parameter
func tsParamTypeRaw(p *sitter.Node, src []byte) string {
	if p == nil {
		return ""
	}
	ta := p.ChildByFieldName("type")
	if ta == nil {
		for i := 0; i < int(p.NamedChildCount()); i++ {
			c := p.NamedChild(i)
			if c != nil && c.Type() == "type_annotation" {
				ta = c
				break
			}
		}
	}
	if ta == nil {
		return ""
	}
	for i := 0; i < int(ta.NamedChildCount()); i++ {
		c := ta.NamedChild(i)
		if c == nil {
			continue
		}
		return strings.TrimSpace(c.Content(src))
	}
	return ""
}

// canonicalizeTSTypeRef normalizes a TS type reference, stripping generic wrappers and modifiers
func canonicalizeTSTypeRef(t string) string {
	t = strings.TrimSpace(t)
	if t == "" {
		return ""
	}
	t = strings.TrimPrefix(t, ":")
	t = strings.TrimSpace(t)
	t = strings.TrimPrefix(t, "readonly ")
	for _, wrapper := range []string{"Promise", "Array", "ReadonlyArray", "Awaited"} {
		if strings.HasPrefix(t, wrapper+"<") && strings.HasSuffix(t, ">") {
			inner := t[len(wrapper)+1 : len(t)-1]
			return canonicalizeTSTypeRef(inner)
		}
	}
	for strings.HasSuffix(t, "[]") {
		t = strings.TrimSuffix(t, "[]")
		t = strings.TrimSpace(t)
	}
	for strings.HasPrefix(t, "(") && strings.HasSuffix(t, ")") {
		t = strings.TrimSpace(t[1 : len(t)-1])
	}
	return t
}

// maxTSUnionMembers limits the maximum number of branches when splitting union types
const maxTSUnionMembers = 16

// splitTSUnionType splits a TS type string at top-level | and & boundaries
func splitTSUnionType(t string) []string {
	t = strings.TrimSpace(t)
	if t == "" {
		return nil
	}
	t = strings.TrimPrefix(t, ":")
	t = strings.TrimSpace(t)
	depth := 0
	var parts []string
	cur := strings.Builder{}
	flush := func() {
		if s := strings.TrimSpace(cur.String()); s != "" {
			parts = append(parts, s)
		}
		cur.Reset()
	}
	for i := 0; i < len(t); i++ {
		c := t[i]
		switch c {
		case '<', '(', '{', '[':
			depth++
		case '>', ')', '}', ']':
			if depth > 0 {
				depth--
			}
		case '|', '&':
			if depth == 0 {
				flush()
				if len(parts) > maxTSUnionMembers {
					return nil
				}
				continue
			}
		}
		cur.WriteByte(c)
	}
	flush()
	if len(parts) > maxTSUnionMembers {
		return nil
	}
	return parts
}

// isTSPrimitive checks if the type name is a TS built-in primitive type
func isTSPrimitive(t string) bool {
	switch t {
	case "", "void", "any", "unknown", "never", "null", "undefined",
		"string", "number", "boolean", "bigint", "symbol", "object",
		"this", "true", "false":
		return true
	}
	return false
}

// tsCallableNode extracts the callable function shape node (with parameters field)
func tsCallableNode(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	if node.ChildByFieldName("parameters") != nil {
		return node
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if found := tsCallableNode(child); found != nil {
			return found
		}
	}
	return node
}
