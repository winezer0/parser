package golang

import (
	"strconv"
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

// goEnclosingFuncBody finds the nearest function node from n upwards and returns its body block
func goEnclosingFuncBody(n *sitter.Node) *sitter.Node {
	for cur := n; cur != nil; cur = cur.Parent() {
		switch cur.Type() {
		case "function_declaration", "method_declaration", "func_literal":
			return cur.ChildByFieldName("body")
		}
	}
	return nil
}

// goAssignHasTarget checks whether there is a specified name on the left side of assignment_statement / short_var_declaration
func goAssignHasTarget(assign *sitter.Node, name string, src []byte) bool {
	left := assign.ChildByFieldName("left")
	if left == nil {
		return false
	}
	for i := 0; i < int(left.NamedChildCount()); i++ {
		c := left.NamedChild(i)
		if c != nil && c.Type() == "identifier" && c.Content(src) == name {
			return true
		}
	}
	return false
}

// goAssignRHSExpr returns the expression corresponding to name on the right side of the assignment statement
func goAssignRHSExpr(assign *sitter.Node, name string, src []byte) *sitter.Node {
	left := assign.ChildByFieldName("left")
	right := assign.ChildByFieldName("right")
	if left == nil || right == nil || right.NamedChildCount() == 0 {
		return nil
	}
	idx := -1
	for i := 0; i < int(left.NamedChildCount()); i++ {
		c := left.NamedChild(i)
		if c != nil && c.Type() == "identifier" && c.Content(src) == name {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil
	}
	if left.NamedChildCount() == right.NamedChildCount() {
		return right.NamedChild(idx)
	}
	return nil
}

// goIsEnvRead detects whether call_expression is os.Getenv / os.LookupEnv
func goIsEnvRead(call *sitter.Node, src []byte) bool {
	fn := call.ChildByFieldName("function")
	if fn == nil || fn.Type() != "selector_expression" {
		return false
	}
	op := fn.ChildByFieldName("operand")
	field := fn.ChildByFieldName("field")
	if op == nil || field == nil || op.Content(src) != "os" {
		return false
	}
	switch field.Content(src) {
	case "Getenv", "LookupEnv":
		return true
	}
	return false
}

// goIsCmpOr checks whether call_expression is cmp.Or
func goIsCmpOr(call *sitter.Node, src []byte) bool {
	fn := call.ChildByFieldName("function")
	if fn == nil || fn.Type() != "selector_expression" {
		return false
	}
	op := fn.ChildByFieldName("operand")
	field := fn.ChildByFieldName("field")
	return op != nil && field != nil &&
		op.Content(src) == "cmp" && field.Content(src) == "Or"
}

// goStringLiteralValue returns the value of a string literal, non-literal returns false
func goStringLiteralValue(n *sitter.Node, src []byte) (string, bool) {
	if n == nil {
		return "", false
	}
	switch n.Type() {
	case "interpreted_string_literal", "raw_string_literal":
		value, err := strconv.Unquote(n.Content(src))
		return value, err == nil
	}
	return "", false
}

// goArgDefaultValue Reduce expression to default value - string literal (isConst=false) or constant reference (isConst=true)
func goArgDefaultValue(node *sitter.Node, src []byte) (val string, isConst bool, ok bool) {
	if node == nil {
		return "", false, false
	}
	if lit, okk := goStringLiteralValue(node, src); okk {
		return lit, false, true
	}
	switch node.Type() {
	case "identifier":
		return node.Content(src), true, true
	case "selector_expression":
		if field := node.ChildByFieldName("field"); field != nil {
			return field.Content(src), true, true
		}
	}
	return "", false, false
}

// goCallEnvDefaultLiteral parses cmp.Or(os.Getenv("KEY"), "Default") pattern
func goCallEnvDefaultLiteral(call *sitter.Node, src []byte) (val string, isConst bool, ok bool) {
	if !goIsCmpOr(call, src) {
		return "", false, false
	}
	args := call.ChildByFieldName("arguments")
	if args == nil {
		return "", false, false
	}
	hasEnvRead := false
	firstVal := ""
	firstConst := false
	haveDefault := false
	for i := 0; i < int(args.NamedChildCount()); i++ {
		c := args.NamedChild(i)
		if c == nil {
			continue
		}
		if c.Type() == "call_expression" && goIsEnvRead(c, src) {
			hasEnvRead = true
			continue
		}
		if v, isC, okk := goArgDefaultValue(c, src); okk && !haveDefault {
			firstVal, firstConst, haveDefault = v, isC, true
		}
	}
	if hasEnvRead && haveDefault {
		return firstVal, firstConst, true
	}
	return "", false, false
}

// goEnvHelperDefaultLiteral recognizes env-or-default helper functions in allow-list
func goEnvHelperDefaultLiteral(call *sitter.Node, src []byte, extra map[string]bool) (val string, isConst bool, ok bool) {
	fn := call.ChildByFieldName("function")
	if fn == nil {
		return "", false, false
	}
	var callee string
	switch fn.Type() {
	case "identifier":
		callee = fn.Content(src)
	case "selector_expression":
		if field := fn.ChildByFieldName("field"); field != nil {
			callee = field.Content(src)
		}
	}
	if callee == "" {
		return "", false, false
	}
	matched := false
	for _, name := range goEnvHelperNames {
		if strings.EqualFold(callee, name) {
			matched = true
			break
		}
	}
	if !matched && extra[strings.ToLower(callee)] {
		matched = true
	}
	if !matched {
		return "", false, false
	}
	args := call.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() < 2 {
		return "", false, false
	}
	return goArgDefaultValue(args.NamedChild(1), src)
}

// goEnvHelperHeuristicDefault heuristic identifies helper functions with names containing "env"
func goEnvHelperHeuristicDefault(call *sitter.Node, src []byte) (val string, isConst bool, ok bool) {
	fn := call.ChildByFieldName("function")
	if fn == nil {
		return "", false, false
	}
	var callee string
	switch fn.Type() {
	case "identifier":
		callee = fn.Content(src)
	case "selector_expression":
		if field := fn.ChildByFieldName("field"); field != nil {
			callee = field.Content(src)
		}
	}
	if callee == "" || !strings.Contains(strings.ToLower(callee), "env") {
		return "", false, false
	}
	args := call.ChildByFieldName("arguments")
	if args == nil || args.NamedChildCount() < 2 {
		return "", false, false
	}
	return goArgDefaultValue(args.NamedChild(1), src)
}

// goIdentIsFileConst checks whether ident is a package-level constant name of the same file
func goIdentIsFileConst(fromNode *sitter.Node, ident string, src []byte) bool {
	root := fromNode
	for root.Parent() != nil {
		root = root.Parent()
	}
	found := false
	walkAST(root, func(n *sitter.Node) bool {
		if n == nil || found {
			return false
		}
		if n.Type() == "const_spec" && goIsTopLevelConstSpec(n, root) {
			nm := n.ChildByFieldName("name")
			if nm == nil && n.NamedChildCount() > 0 {
				nm = n.NamedChild(0)
			}
			if nm != nil && nm.Content(src) == ident {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

// goIsTopLevelConstSpec reports whether a const specification belongs to the source file scope.
func goIsTopLevelConstSpec(spec, root *sitter.Node) bool {
	if spec == nil || root == nil {
		return false
	}
	for current := spec.Parent(); current != nil; current = current.Parent() {
		if current.Equal(root) {
			return true
		}
		switch current.Type() {
		case "function_declaration", "method_declaration", "func_literal":
			return false
		}
	}
	return false
}

// goTemporalEnvDefaultName resolves the env-default assignment chain of bare-identifier dispatch name
// Support cmp.Or(os.Getenv, "lit") / os.Getenv + if-empty assignment / allow-list / heuristic
func goTemporalEnvDefaultName(callNode *sitter.Node, name string, src []byte, extra map[string]bool) (litDef string, constName string, source string, ok bool) {
	body := goEnclosingFuncBody(callNode)
	if body == nil {
		return "", "", "", false
	}
	limit := callNode.StartByte()
	var assigns []*sitter.Node
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		if n.Type() == "func_literal" {
			return
		}
		if (n.Type() == "short_var_declaration" || n.Type() == "assignment_statement") &&
			n.StartByte() < limit && goAssignHasTarget(n, name, src) {
			assigns = append(assigns, n)
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(body)
	resLit := ""
	resConst := ""
	resolvedSource := ""
	resolvedOK := false
	envReadSeen := false
	commit := func(val string, isConst bool, trustedSource string) {
		if isConst {
			resLit, resConst = "", val
			if trustedSource == "heuristic" {
				resolvedSource = "heuristic"
			} else {
				resolvedSource = "const_ref"
			}
		} else {
			resLit, resConst, resolvedSource = val, "", trustedSource
		}
		resolvedOK = true
		envReadSeen = false
	}
	clear := func() {
		resLit, resConst, resolvedSource, resolvedOK, envReadSeen = "", "", "", false, false
	}
	for _, a := range assigns {
		rhs := goAssignRHSExpr(a, name, src)
		switch {
		case rhs == nil:
			clear()
		case rhs.Type() == "call_expression" && goIsEnvRead(rhs, src):
			clear()
			envReadSeen = true
		case rhs.Type() == "call_expression":
			if v, isC, okk := goCallEnvDefaultLiteral(rhs, src); okk {
				commit(v, isC, "os_getenv")
			} else if v, isC, okk := goEnvHelperDefaultLiteral(rhs, src, extra); okk {
				commit(v, isC, "allowlist")
			} else if v, isC, okk := goEnvHelperHeuristicDefault(rhs, src); okk {
				commit(v, isC, "heuristic")
			} else {
				clear()
			}
		default:
			if v, isC, okk := goArgDefaultValue(rhs, src); okk && envReadSeen {
				commit(v, isC, "os_getenv")
			} else {
				clear()
			}
		}
	}
	return resLit, resConst, resolvedSource, resolvedOK
}

// goTemporalVarTrace traces the variable assignment of bare-identifier dispatch name
// Returns the last literal/const/func-return-name assigned to name
func goTemporalVarTrace(callNode *sitter.Node, name string, src []byte) (litDef, constName string, ok bool) {
	body := goEnclosingFuncBody(callNode)
	if body == nil {
		return "", "", false
	}
	limit := callNode.StartByte()
	var rhs *sitter.Node
	assigns := 0
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		if n.Type() == "short_var_declaration" && !goNodeContains(enclosingGoBindingScope(n), callNode) {
			return
		}
		if (n.Type() == "short_var_declaration" || n.Type() == "assignment_statement") &&
			n.StartByte() < limit && goAssignHasTarget(n, name, src) {
			assigns++
			rhs = goAssignRHSExpr(n, name, src)
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(body)
	if assigns != 1 || rhs == nil {
		return "", "", false
	}
	switch rhs.Type() {
	case "interpreted_string_literal", "raw_string_literal":
		if v, okk := goStringLiteralValue(rhs, src); okk && v != "" {
			return v, "", true
		}
	case "identifier":
		if cn := rhs.Content(src); len(cn) > 2 && cn != name && goIdentIsFileConst(callNode, cn, src) {
			return "", cn, true
		}
	case "selector_expression":
		if field := rhs.ChildByFieldName("field"); field != nil {
			if cn := field.Content(src); len(cn) > 2 {
				return "", cn, true
			}
		}
	case "call_expression":
		if goIsEnvRead(rhs, src) {
			return "", "", false
		}
		if a := rhs.ChildByFieldName("arguments"); a != nil && a.NamedChildCount() > 0 {
			return "", "", false
		}
		if lit, cn, okk := goTemporalFuncReturnName(rhs, callNode, src); okk {
			return lit, cn, true
		}
	}
	return "", "", false
}
