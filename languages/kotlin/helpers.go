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
func kotlinReceiverTypeForCall(callNode *sitter.Node, receiver string, tenv typeEnv, aliases kotlinAliasMap, src []byte) string {
	if typeName := tenv[receiver]; typeName != "" {
		return resolveKotlinTypeName(typeName, aliases)
	}
	for node := callNode; node != nil; node = node.Parent() {
		if node.Type() != "function_declaration" {
			continue
		}
		if typeName := kotlinLocalReceiverType(node, callNode, receiver, aliases, src); typeName != "" {
			return typeName
		}
		return resolveKotlinTypeName(kotlinParamType(node, receiver, src), aliases)
	}
	return ""
}

// kotlinLocalReceiverType resolves explicit and constructor-inferred locals before a call.
func kotlinLocalReceiverType(functionNode, callNode *sitter.Node, receiver string, aliases kotlinAliasMap, src []byte) string {
	if functionNode == nil || callNode == nil || receiver == "" {
		return ""
	}
	types := make(map[string]string)
	var walk func(*sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil || node.StartPoint().Row > callNode.StartPoint().Row {
			return
		}
		if node != functionNode && node.Type() == "function_declaration" {
			return
		}
		switch node.Type() {
		case "property_declaration":
			name, typeName := kotlinLocalDeclaration(node, aliases, src)
			if name != "" && typeName != "" {
				types[name] = typeName
			}
		case "assignment":
			name := kotlinAssignedName(node, src)
			if name != "" {
				if typeName := kotlinConstructorType(node.NamedChild(1), src); typeName != "" {
					types[name] = resolveKotlinTypeName(typeName, aliases)
				} else if right := node.NamedChild(1); right != nil && right.Type() == "simple_identifier" {
					types[name] = types[right.Content(src)]
				}
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(functionNode)
	return types[receiver]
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
	if left.Type() == "directly_assignable_expression" && left.NamedChildCount() > 0 {
		child := left.NamedChild(0)
		if child != nil && child.Type() == "simple_identifier" {
			return child.Content(src)
		}
	}
	return ""
}

func kotlinReceiverRootType(receiver string, aliases kotlinAliasMap) string {
	receiver = strings.TrimSpace(receiver)
	if receiver == "" {
		return ""
	}
	if idx := strings.Index(receiver, "."); idx >= 0 {
		receiver = receiver[:idx]
	}
	return resolveKotlinTypeName(receiver, aliases)
}

func kotlinArgCountByName(result *basetypes.ExtractionResult, callerID string, name string) *basetypes.ArityRange {
	if result == nil {
		return nil
	}
	nodes := result.Nodes
	if result.FileAnalysisIndex != nil {
		nodes = result.FileAnalysisIndex.FunctionsNamed(name)
	}
	for _, node := range nodes {
		if node == nil {
			continue
		}
		if node.Name != name {
			continue
		}
		if node.Kind != basetypes.KindFunction && node.Kind != basetypes.KindMethod {
			continue
		}
		return node.ArgCount
	}
	return nil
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

// funcRange is the shared read-only function range index.
type funcRange = basetypes.FuncRangeIndex

// findEnclosingKotlinContainer Finds the class, object, or companion object container in which a function is located.
func findEnclosingKotlinContainer(node *sitter.Node) *sitter.Node {
	for current := node; current != nil; current = current.Parent() {
		switch current.Type() {
		case "class_declaration", "object_declaration", "companion_object":
			return current
		}
	}
	return nil
}

// kotlinContainerName reads the class or object container name.
func kotlinContainerName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if kotlinIsCompanionObject(node, src) {
		if owner := findEnclosingKotlinTypeOwner(node); owner != nil {
			return kotlinContainerName(owner, src)
		}
	}
	for index := 0; index < int(node.ChildCount()); index++ {
		child := node.Child(index)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "type_identifier", "simple_identifier":
			return strings.TrimSpace(child.Content(src))
		}
	}
	return ""
}

func findEnclosingKotlinTypeOwner(node *sitter.Node) *sitter.Node {
	for current := node.Parent(); current != nil; current = current.Parent() {
		if current.Type() == "class_declaration" {
			return current
		}
	}
	return nil
}

func kotlinObjectName(node *sitter.Node, src []byte) string {
	if node == nil || (node.Type() != "object_declaration" && node.Type() != "companion_object") {
		return ""
	}
	text := strings.TrimSpace(node.Content(src))
	text = strings.TrimPrefix(text, "companion object")
	text = strings.TrimPrefix(text, "object")
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	for _, sep := range []string{"{", ":", "\n"} {
		if idx := strings.Index(text, sep); idx >= 0 {
			text = text[:idx]
		}
	}
	return strings.TrimSpace(text)
}

func kotlinIsCompanionObject(node *sitter.Node, src []byte) bool {
	if node == nil {
		return false
	}
	if node.Type() == "companion_object" {
		return true
	}
	if node.Type() != "object_declaration" {
		return false
	}
	return strings.Contains(node.Content(src), "companion object")
}

// kotlinNodeHasChildType determines whether the node contains a certain direct child node type.
func kotlinNodeHasChildType(node *sitter.Node, typ string) bool {
	if node == nil {
		return false
	}
	for index := 0; index < int(node.ChildCount()); index++ {
		child := node.Child(index)
		if child != nil && child.Type() == typ {
			return true
		}
	}
	return false
}

// kotlinFindChild finds the first direct child of a matching type.
func kotlinFindChild(node *sitter.Node, typ string) *sitter.Node {
	if node == nil {
		return nil
	}
	for index := 0; index < int(node.ChildCount()); index++ {
		child := node.Child(index)
		if child != nil && child.Type() == typ {
			return child
		}
	}
	return nil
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
					writes = append(writes, kotlinDeferredWrite{name: field, receiver: recv, line: int(node.StartPoint().Row) + 1})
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
					reads = append(reads, kotlinDeferredRead{name: field, receiver: recv, line: int(node.StartPoint().Row) + 1})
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
			return parent.NamedChildCount() > 0 && parent.NamedChild(0) == current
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
		if first == nil || first.Type() != "simple_identifier" {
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
		return parent.NamedChild(0) == node
	}
	if parent != nil && parent.Type() == "directly_assignable_expression" {
		assignment := parent.Parent()
		return assignment != nil && assignment.Type() == "assignment" && assignment.NamedChild(0) == parent
	}
	return false
}
