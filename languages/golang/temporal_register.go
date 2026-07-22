package golang

import (
	sitter "github.com/winezer0/parser/tsitter"
)

// goTemporalFuncReturnName parses the return value of a parameterless function/method call
// Locate the function declaration in the same file and extract the unique return expression (string literal / const reference / selector)
func goTemporalFuncReturnName(call, fromNode *sitter.Node, src []byte) (litDef, constName string, ok bool) {
	fn := call.ChildByFieldName("function")
	if fn == nil || fn.Type() != "identifier" {
		return "", "", false
	}
	callee := fn.Content(src)
	if callee == "" {
		return "", "", false
	}
	root := fromNode
	for root.Parent() != nil {
		root = root.Parent()
	}
	var decl *sitter.Node
	walkAST(root, func(n *sitter.Node) bool {
		if n == nil || decl != nil {
			return false
		}
		if n.Type() == "function_declaration" {
			if nm := n.ChildByFieldName("name"); nm != nil && nm.Content(src) == callee {
				decl = n
				return false
			}
		}
		return true
	})
	if decl == nil {
		return "", "", false
	}
	body := decl.ChildByFieldName("body")
	if body == nil {
		return "", "", false
	}
	var ret *sitter.Node
	count := 0
	walkAST(body, func(n *sitter.Node) bool {
		if n == nil {
			return false
		}
		if n.Type() == "return_statement" {
			count++
			if n.NamedChildCount() == 1 {
				ret = n.NamedChild(0)
			}
		}
		return true
	})
	if count != 1 || ret == nil {
		return "", "", false
	}
	if ret.Type() == "expression_list" {
		if ret.NamedChildCount() != 1 {
			return "", "", false
		}
		ret = ret.NamedChild(0)
	}
	if ret == nil {
		return "", "", false
	}
	switch ret.Type() {
	case "interpreted_string_literal", "raw_string_literal":
		if v, okk := goStringLiteralValue(ret, src); okk && v != "" {
			return v, "", true
		}
	case "identifier":
		if cn := ret.Content(src); len(cn) > 2 {
			return "", cn, true
		}
	case "selector_expression":
		if field := ret.ChildByFieldName("field"); field != nil {
			if cn := field.Content(src); len(cn) > 2 {
				return "", cn, true
			}
		}
	}
	return "", "", false
}

// goTemporalRegisterStructType extracts the structure type name from RegisterActivities(&MyStruct{})
// Processing &T{}(unary_expression + composite_literal), T{}(composite_literal), *T(pointer_type)
func goTemporalRegisterStructType(callNode *sitter.Node, src []byte) string {
	if callNode == nil || callNode.Type() != "call_expression" {
		return ""
	}
	args := callNode.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() == 0 {
		return ""
	}
	arg := args.NamedChild(0)
	if arg == nil {
		return ""
	}
	if arg.Type() == "unary_expression" {
		if op := arg.ChildByFieldName("operand"); op != nil {
			arg = op
		}
	}
	if arg.Type() != "composite_literal" {
		return ""
	}
	typ := arg.ChildByFieldName("type")
	if typ == nil {
		return ""
	}
	switch typ.Type() {
	case "type_identifier":
		return typ.Content(src)
	case "qualified_type":
		if name := typ.ChildByFieldName("name"); name != nil {
			return name.Content(src)
		}
	case "pointer_type":
		if inner := typ.ChildByFieldName("type"); inner != nil {
			switch inner.Type() {
			case "type_identifier":
				return inner.Content(src)
			case "qualified_type":
				if name := inner.ChildByFieldName("name"); name != nil {
					return name.Content(src)
				}
			}
		}
	}
	return ""
}

// goTemporalRegisterNameOverride from RegisterActivityWithOptions/RegisterWorkflowWithOptions
// Extract the literal value of the Name field from the second parameter (RegisterOptions{Name: "..."})
func goTemporalRegisterNameOverride(callNode *sitter.Node, src []byte) string {
	if callNode == nil || callNode.Type() != "call_expression" {
		return ""
	}
	args := callNode.ChildByFieldName("arguments")
	if args == nil {
		return ""
	}
	var opts *sitter.Node
	count := 0
	for i := 0; i < int(args.NamedChildCount()); i++ {
		c := args.NamedChild(i)
		if c == nil {
			continue
		}
		count++
		if count == 2 {
			opts = c
			break
		}
	}
	if opts == nil {
		return ""
	}
	if opts.Type() == "unary_expression" {
		if op := opts.ChildByFieldName("operand"); op != nil {
			opts = op
		}
	}
	if opts.Type() != "composite_literal" {
		return ""
	}
	body := opts.ChildByFieldName("body")
	if body == nil {
		return ""
	}
	unwrap := func(n *sitter.Node) *sitter.Node {
		if n != nil && n.Type() == "literal_element" && n.NamedChildCount() == 1 {
			return n.NamedChild(0)
		}
		return n
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		kv := body.NamedChild(i)
		if kv == nil || kv.Type() != "keyed_element" || kv.NamedChildCount() < 2 {
			continue
		}
		key := unwrap(kv.NamedChild(0))
		val := unwrap(kv.NamedChild(1))
		if key == nil || val == nil || key.Content(src) != "Name" {
			continue
		}
		if lit, ok := goStringLiteralValue(val, src); ok {
			return lit
		}
	}
	return ""
}
