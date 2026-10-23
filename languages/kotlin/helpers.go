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
func kotlinReceiverTypeForCall(callNode *sitter.Node, receiver string, aliases kotlinAliasMap, src []byte, query basetypes.LexicalQuery) string {
	if receiver == "this" {
		return kotlinThisReceiverType(callNode, src)
	}
	if callNode == nil || query == nil {
		return ""
	}
	if receiverNode := kotlinCallReceiverNode(callNode); receiverNode != nil && receiverNode.Content(src) == receiver {
		if name := kotlinSimpleReceiverName(receiverNode, src); name != "" {
			receiver = name
		}
	}
	at := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(callNode.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(callNode.StartPoint().Column)}
	selected := query.Lookup(receiver, at)
	if selected.Binding.Name == "" || selected.State == basetypes.LexicalUninitialized {
		return ""
	}
	context := kotlinBranchContext{aliases: aliases, src: src, query: query, declaration: selected.Binding.Declaration}
	return kotlinBindingReceiverType(callNode, receiver, selected.Binding.TypeName, context)
}

// kotlinBindingReceiverType applies value-flow evidence only to the selected lexical declaration.
func kotlinBindingReceiverType(callNode *sitter.Node, receiver, initial string, context kotlinBranchContext) string {
	root := callNode
	for root.Parent() != nil {
		root = root.Parent()
	}
	typeName := resolveKotlinTypeName(initial, context.aliases)
	found := typeName != ""
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil || node.StartByte() > callNode.StartByte() {
			return
		}
		if (node.Type() == "function_declaration" || node.Type() == "lambda_literal" || node.Type() == "anonymous_function") && !kotlinNodeContains(node, callNode) {
			return
		}
		if node.EndByte() <= callNode.StartByte() {
			switch node.Type() {
			case "if_expression", "when_expression":
				typeName, found = kotlinJoinReceiverBranches(node, receiver, typeName, found, context)
				return
			case "for_statement", "while_statement", "do_while_statement", "try_expression":
				return
			}
		}
		switch node.Type() {
		case "property_declaration":
			decl := kotlinFindChild(node, "variable_declaration")
			name := kotlinFindChild(decl, "simple_identifier")
			if name != nil && kotlinSourcePosition(name) == context.declaration && node.EndByte() <= callNode.StartByte() {
				typeName = resolveKotlinTypeName(initial, context.aliases)
				if typeName == "" {
					typeName = kotlinReceiverValueType(kotlinLocalDeclarationInit(node), context)
				}
				found = true
			}
		case "assignment":
			if node.EndByte() <= callNode.StartByte() && kotlinAssignmentMatches(node, receiver, context) {
				typeName, found = kotlinReceiverValueType(node.NamedChild(1), context), true
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(root)
	return typeName
}

// kotlinSourcePosition converts an identifier or expression location into the public contract.
func kotlinSourcePosition(node *sitter.Node) basetypes.LexicalPosition {
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)}
}

// kotlinAssignmentMatches uses the shared query to reject assignments to sibling or shadowing slots.
func kotlinAssignmentMatches(node *sitter.Node, receiver string, context kotlinBranchContext) bool {
	if kotlinAssignedName(node, context.src) != receiver || context.query == nil || context.declaration == (basetypes.LexicalPosition{}) {
		return false
	}
	selected := context.query.Lookup(receiver, kotlinSourcePosition(node.NamedChild(0)))
	return selected.Binding.Name == receiver && selected.Binding.Declaration == context.declaration
}

// kotlinReceiverValueType preserves constructor and alias evidence after lexical selection.
func kotlinReceiverValueType(node *sitter.Node, context kotlinBranchContext) string {
	if node == nil {
		return ""
	}
	if node.Type() == "simple_identifier" {
		return kotlinReceiverTypeForCall(node, node.Content(context.src), context.aliases, context.src, context.query)
	}
	name := kotlinConstructorType(node, context.src)
	if name == "" || kotlinCallableNameShadowed(node, name, context.query) {
		return ""
	}
	return resolveKotlinTypeName(name, context.aliases)
}

// kotlinNodeContains reports whether one AST range encloses another.
func kotlinNodeContains(parent, child *sitter.Node) bool {
	return parent != nil && child != nil && parent.StartByte() <= child.StartByte() && child.EndByte() <= parent.EndByte()
}

// kotlinCallableNameShadowed reports whether a visible local binding shadows a type-like call name.
func kotlinCallableNameShadowed(callNode *sitter.Node, name string, query basetypes.LexicalQuery) bool {
	if callNode == nil || name == "" {
		return false
	}
	if query == nil {
		return true
	}
	at := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(callNode.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(callNode.StartPoint().Column)}
	selected := query.Lookup(name, at)
	if selected.State == basetypes.LexicalAbsent {
		return false
	}
	return selected.State != basetypes.LexicalBound || selected.Binding.Kind != basetypes.LexicalType && selected.Binding.Kind != basetypes.LexicalImport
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
