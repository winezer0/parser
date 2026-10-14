package kotlin

import (
	"strings"
	"unicode"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// normalizeKotlinTypeName Normalizes Kotlin type names.
func normalizeKotlinTypeName(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = strings.TrimPrefix(s, "val ")
	s = strings.TrimPrefix(s, "var ")
	if i := strings.Index(s, "<"); i >= 0 {
		s = s[:i]
	}
	if i := strings.LastIndex(s, "."); i >= 0 {
		s = s[i+1:]
	}
	return strings.TrimSpace(s)
}

func resolveKotlinTypeName(raw string, aliases kotlinAliasMap) string {
	name := normalizeKotlinTypeName(raw)
	if name == "" {
		return ""
	}
	if aliases != nil {
		if resolved := aliases[name]; resolved != "" {
			return resolved
		}
	}
	return name
}

// kotlinReceiverTypeForCall resolves a member-call receiver from file and function scope.
func kotlinReceiverTypeForCall(callNode *sitter.Node, receiver string, aliases kotlinAliasMap, src []byte) string {
	if receiver == "this" {
		return kotlinThisReceiverType(callNode, src)
	}
	if receiverNode := kotlinCallReceiverNode(callNode); receiverNode != nil && receiverNode.Content(src) == receiver {
		if name := kotlinSimpleReceiverName(receiverNode, src); name != "" {
			receiver = name
		}
	}
	for node := callNode; node != nil; node = node.Parent() {
		if typeName, found := kotlinControlReceiverType(node, receiver, aliases, src); found {
			return typeName
		}
		if node.Type() != "function_declaration" {
			continue
		}
		if typeName, found := kotlinLocalReceiverType(node, callNode, receiver, aliases, src); found {
			return typeName
		}
		if typeName := kotlinParamType(node, receiver, src); typeName != "" {
			return resolveKotlinTypeName(typeName, aliases)
		}
	}
	if callNode != nil {
		root := callNode
		for root.Parent() != nil {
			root = root.Parent()
		}
		if typeName, found := kotlinLocalReceiverType(root, callNode, receiver, aliases, src); found {
			return typeName
		}
	}
	return ""
}

// kotlinControlReceiverType reads lambda and catch parameters at their lexical site.
func kotlinControlReceiverType(node *sitter.Node, receiver string, aliases kotlinAliasMap, src []byte) (string, bool) {
	if node == nil || receiver == "" {
		return "", false
	}
	if node.Type() == "catch_block" {
		name := kotlinFindChild(node, "simple_identifier")
		if name != nil && name.Content(src) == receiver {
			typeNode := kotlinFindChild(node, "user_type")
			if typeNode != nil {
				return resolveKotlinTypeName(typeNode.Content(src), aliases), true
			}
			return "", true
		}
	}
	if node.Type() != "lambda_literal" {
		return "", false
	}
	params := kotlinFindChild(node, "lambda_parameters")
	if params == nil {
		return "", false
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param == nil || param.Type() != "variable_declaration" {
			continue
		}
		name := kotlinFindChild(param, "simple_identifier")
		if name == nil || name.Content(src) != receiver {
			continue
		}
		for _, kind := range []string{"user_type", "nullable_type"} {
			if typeNode := kotlinFindChild(param, kind); typeNode != nil {
				return resolveKotlinTypeName(typeNode.Content(src), aliases), true
			}
		}
		return "", true
	}
	return "", false
}

// kotlinLocalReceiverType resolves explicit and constructor-inferred locals before a call.
func kotlinLocalReceiverType(functionNode, callNode *sitter.Node, receiver string, aliases kotlinAliasMap, src []byte) (string, bool) {
	if functionNode == nil || callNode == nil || receiver == "" {
		return "", false
	}
	typeName, found := "", false
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil || node.StartByte() > callNode.StartByte() {
			return
		}
		if node != functionNode && (node.Type() == "function_declaration" || node.Type() == "lambda_literal" || node.Type() == "anonymous_function") && (functionNode.Type() == "source_file" || !kotlinNodeContains(node, callNode)) {
			return
		}
		if (node.Type() == "if_expression" || node.Type() == "when_expression") && node.EndByte() <= callNode.StartByte() && kotlinDeclarationVisible(node, callNode) {
			typeName, found = kotlinJoinReceiverBranches(node, receiver, typeName, found, kotlinBranchContext{aliases: aliases, src: src})
			return
		}
		switch node.Type() {
		case "property_declaration":
			name, declaredType := kotlinLocalDeclaration(node, aliases, src)
			if name == receiver && node.EndByte() <= callNode.StartByte() && kotlinDeclarationVisible(node, callNode) {
				typeName, found = declaredType, true
			}
		case "assignment":
			name := kotlinAssignedName(node, src)
			if name == receiver && node.EndByte() <= callNode.StartByte() && kotlinDeclarationVisible(node, callNode) {
				right := node.NamedChild(1)
				typeName = resolveKotlinTypeName(kotlinConstructorType(right, src), aliases)
				if typeName == "" && right != nil && right.Type() == "simple_identifier" {
					typeName = kotlinReceiverTypeForCall(right, right.Content(src), aliases, src)
				}
				found = true
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(functionNode)
	return typeName, found
}

// kotlinNodeContains reports whether one AST range encloses another.
func kotlinNodeContains(parent, child *sitter.Node) bool {
	return parent != nil && child != nil && parent.StartByte() <= child.StartByte() && child.EndByte() <= parent.EndByte()
}

// kotlinDeclarationVisible rejects bindings from sibling blocks and lambdas.
func kotlinDeclarationVisible(declaration, site *sitter.Node) bool {
	for parent := declaration.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "function_body", "statements", "control_structure_body", "lambda_literal", "anonymous_function", "function_declaration":
			if !kotlinNodeContains(parent, site) {
				return false
			}
		}
	}
	return true
}

// kotlinCallableNameShadowed reports whether a visible local binding shadows a type-like call name.
func kotlinCallableNameShadowed(callNode *sitter.Node, name string, src []byte) bool {
	if callNode == nil || name == "" {
		return false
	}
	var callable *sitter.Node
	for parent := callNode.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() == "catch_block" {
			if declared := kotlinFindChild(parent, "simple_identifier"); declared != nil && declared.Content(src) == name {
				return true
			}
		}
		if parent.Type() == "lambda_literal" || parent.Type() == "anonymous_function" {
			parameters := kotlinFindChild(parent, "lambda_parameters")
			if parameters != nil {
				for index := 0; index < int(parameters.NamedChildCount()); index++ {
					parameter := parameters.NamedChild(index)
					if parameter == nil || parameter.Type() != "variable_declaration" {
						continue
					}
					if declared := kotlinFindChild(parameter, "simple_identifier"); declared != nil && declared.Content(src) == name {
						return true
					}
				}
			}
		}
		if parent.Type() == "function_declaration" {
			callable = parent
			if kotlinParamType(parent, name, src) != "" {
				return true
			}
			break
		}
	}
	if callable == nil {
		return false
	}
	var walk func(*sitter.Node) bool
	walk = func(node *sitter.Node) bool {
		if node == nil || node.StartByte() >= callNode.StartByte() {
			return false
		}
		if node.Type() == "property_declaration" && kotlinDeclarationVisible(node, callNode) {
			declared, _ := kotlinLocalDeclaration(node, nil, src)
			if declared == name {
				return true
			}
		}
		for index := 0; index < int(node.NamedChildCount()); index++ {
			if walk(node.NamedChild(index)) {
				return true
			}
		}
		return false
	}
	return walk(callable)
}

// kotlinLocalDeclaration extracts a local variable type or constructor inference.
func kotlinLocalDeclaration(node *sitter.Node, aliases kotlinAliasMap, src []byte) (string, string) {
	decl := kotlinFindChild(node, "variable_declaration")
	if decl == nil {
		return "", ""
	}
	name := ""
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		child := decl.NamedChild(i)
		if child != nil && child.Type() == "simple_identifier" {
			name = child.Content(src)
			break
		}
	}
	if name == "" {
		return "", ""
	}
	if typeNode := kotlinFindChild(decl, "user_type"); typeNode != nil {
		return name, resolveKotlinTypeName(typeNode.Content(src), aliases)
	}
	if typeNode := kotlinFindChild(decl, "nullable_type"); typeNode != nil {
		return name, resolveKotlinTypeName(typeNode.Content(src), aliases)
	}
	return name, resolveKotlinTypeName(kotlinConstructorType(kotlinLocalDeclarationInit(node), src), aliases)
}

// kotlinLocalDeclarationInit returns the initializer of a Kotlin property declaration.
func kotlinLocalDeclarationInit(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "variable_declaration", "modifiers", "binding_pattern_kind", "type_parameters", "getter", "setter", "type_constraints":
			continue
		default:
			return child
		}
	}
	return nil
}

// kotlinConstructorType extracts a concrete class name from a constructor call.
func kotlinConstructorType(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if node.Type() == "call_expression" && node.NamedChildCount() > 0 {
		name := strings.TrimSpace(node.NamedChild(0).Content(src))
		if name != "" && unicode.IsUpper([]rune(name)[0]) {
			return name
		}
	}
	return ""
}

// kotlinAssignedName extracts a simple local assignment target.
func kotlinAssignedName(node *sitter.Node, src []byte) string {
	if node == nil || node.NamedChildCount() == 0 {
		return ""
	}
	left := node.NamedChild(0)
	if left == nil {
		return ""
	}
	if left.Type() == "simple_identifier" {
		return left.Content(src)
	}
	if left.Type() == "directly_assignable_expression" && left.NamedChildCount() == 1 {
		child := left.NamedChild(0)
		if child != nil && child.Type() == "simple_identifier" {
			return child.Content(src)
		}
	}
	return ""
}

// findKotlinAssignmentTargets scans the AST for assignment expressions and read expressions of the form x.prop = value
func findKotlinAssignmentTargets(root *sitter.Node, src []byte, _ int) ([]kotlinDeferredWrite, []kotlinDeferredRead) {
	var writes []kotlinDeferredWrite
	var reads []kotlinDeferredRead
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "assignment" {
			left := node.NamedChild(0)
			if left != nil {
				_, recv, field := parseKotlinNavExpr(left, src)
				if recv != "" && field != "" {
					writes = append(writes, kotlinDeferredWrite{name: field, receiver: recv, line: int(node.StartPoint().Row) + 1, col: basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column), node: left})
					if node.ChildCount() > 1 && node.Child(1).Type() != "=" {
						reads = append(reads, kotlinDeferredRead{name: field, receiver: recv, line: int(node.StartPoint().Row) + 1, col: basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column), node: left})
					}
				}
			}
		}
		if node.Type() == "postfix_expression" && node.ChildCount() > 1 {
			operator := node.Child(1).Type()
			if operator == "++" || operator == "--" {
				access := node.NamedChild(0)
				_, recv, field := parseKotlinNavExpr(access, src)
				if recv != "" && field != "" {
					writes = append(writes, kotlinDeferredWrite{name: field, receiver: recv, line: int(node.StartPoint().Row) + 1, col: basetypes.SourceColumnFromTreeSitterColumn(access.StartPoint().Column), node: access})
				}
			}
		}
		if node.Type() == "navigation_expression" {
			if isKotlinCallTargetNavigationNode(node) {
				for i := 0; i < int(node.NamedChildCount()); i++ {
					walk(node.NamedChild(i))
				}
				return
			}
			parent := node.Parent()
			if parent != nil && parent.Type() != "call_expression" && !isKotlinAssignmentTarget(node) {
				_, recv, field := parseKotlinNavExpr(node, src)
				if recv != "" && field != "" {
					reads = append(reads, kotlinDeferredRead{name: field, receiver: recv, line: int(node.StartPoint().Row) + 1, col: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), node: node})
				}
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(root)
	return writes, reads
}

func isKotlinCallTargetNavigationNode(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	current := node
	for current != nil {
		parent := current.Parent()
		if parent == nil {
			return false
		}
		if parent.Type() == "call_expression" {
			return parent.NamedChildCount() > 0 && parent.NamedChild(0).Id() == current.Id()
		}
		current = parent
	}
	return false
}

func parseKotlinNavExpr(node *sitter.Node, src []byte) (isCall bool, receiver, field string) {
	if node == nil {
		return
	}
	if node.Type() == "directly_assignable_expression" {
		if node.NamedChildCount() == 0 {
			return
		}
		if child := node.NamedChild(0); child != nil && child.Type() == "navigation_expression" {
			return parseKotlinNavExpr(child, src)
		}
		first := node.NamedChild(0)
		if first == nil || first.Type() != "simple_identifier" && first.Type() != "this_expression" {
			return
		}
		receiver = strings.TrimSpace(first.Content(src))
		for i := 1; i < int(node.NamedChildCount()); i++ {
			suffix := node.NamedChild(i)
			if suffix == nil || suffix.Type() != "navigation_suffix" {
				continue
			}
			for j := 0; j < int(suffix.NamedChildCount()); j++ {
				child := suffix.NamedChild(j)
				if child != nil && child.Type() == "simple_identifier" {
					field = strings.TrimSpace(child.Content(src))
				}
			}
		}
		return
	}
	if node.Type() != "navigation_expression" {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c == nil {
			continue
		}
		if c.Type() != "navigation_suffix" && receiver == "" {
			receiver = strings.TrimSpace(c.Content(src))
		}
		if c.Type() == "navigation_suffix" {
			for j := 0; j < int(c.NamedChildCount()); j++ {
				sf := c.NamedChild(j)
				if sf != nil && sf.Type() == "simple_identifier" {
					field = strings.TrimSpace(sf.Content(src))
				}
			}
		}
	}
	return
}

// isKotlinAssignmentTarget reports whether a navigation expression is the
// assignable left-hand side of its enclosing assignment.
func isKotlinAssignmentTarget(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	parent := node.Parent()
	if parent != nil && parent.Type() == "assignment" {
		return parent.NamedChild(0).Id() == node.Id()
	}
	if parent != nil && parent.Type() == "directly_assignable_expression" {
		assignment := parent.Parent()
		return assignment != nil && assignment.Type() == "assignment" && assignment.NamedChild(0).Id() == parent.Id()
	}
	return false
}
