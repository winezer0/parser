package javascript

import (
	"strings"

	sitter "github.com/winezer0/parser/tsitter"
)

type jsTypeBinding struct {
	name                 string
	key                  uint32
	scopeStart, scopeEnd uint32
}

type jsTypeEvent struct {
	at                   uint32
	typeName             string
	scopeStart, scopeEnd uint32
}

type jsTypeIndex struct {
	byName  map[string][]jsTypeBinding
	events  map[uint32][]jsTypeEvent
	classes map[string]bool
	src     []byte
}

// jsBuildTypeEnv indexes lexical bindings and constructor evidence by source position.
func jsBuildTypeEnv(root *sitter.Node, src []byte) *jsTypeIndex {
	index := &jsTypeIndex{
		byName: make(map[string][]jsTypeBinding), events: make(map[uint32][]jsTypeEvent),
		classes: make(map[string]bool), src: src,
	}
	if root == nil {
		return index
	}
	index.collect(root, root, root)
	index.collectAssignments(root)
	return index
}

// collect records lexical declarations while retaining the nearest block and callable scopes.
func (index *jsTypeIndex) collect(node, scope, callable *sitter.Node) {
	if node == nil {
		return
	}
	if jsTypeCallable(node) {
		if body := node.ChildByFieldName("body"); body != nil {
			scope, callable = body, body
			index.addParameters(node, body)
		}
	}
	if node.Type() == "catch_clause" {
		scope = node
		index.addParameter(node.ChildByFieldName("parameter"), node)
	}
	if node.Type() == "statement_block" || node.Type() == "for_statement" || node.Type() == "for_in_statement" {
		scope = node
	}
	if node.Type() == "class_declaration" {
		if name := node.ChildByFieldName("name"); name != nil {
			index.classes[name.Content(index.src)] = true
		}
	}
	if node.Type() == "lexical_declaration" {
		index.addDeclaration(node, scope)
	}
	if node.Type() == "variable_declaration" {
		index.addDeclaration(node, callable)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		index.collect(node.NamedChild(i), scope, callable)
	}
}

// jsTypeCallable identifies function syntax that owns a parameter scope.
func jsTypeCallable(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "function_declaration", "function_expression", "generator_function_declaration", "generator_function", "method_definition", "arrow_function":
		return true
	default:
		return false
	}
}

// addParameters prevents an inner parameter from inheriting an outer receiver type.
func (index *jsTypeIndex) addParameters(fn, body *sitter.Node) {
	params := fn.ChildByFieldName("parameters")
	if params != nil {
		for i := 0; i < int(params.NamedChildCount()); i++ {
			index.addParameter(params.NamedChild(i), body)
		}
	}
	index.addParameter(fn.ChildByFieldName("parameter"), body)
}

// addParameter stores every parameter-bound name as an unknown-type binding.
func (index *jsTypeIndex) addParameter(param, body *sitter.Node) {
	if param == nil || body == nil {
		return
	}
	for _, identifier := range jsBindingIdentifiers(param) {
		index.addBinding(identifier, body, body.StartByte(), "")
	}
}

// jsBindingIdentifiers collects bound identifiers, excluding object-pattern property keys.
func jsBindingIdentifiers(pattern *sitter.Node) []*sitter.Node {
	if pattern == nil {
		return nil
	}
	switch pattern.Type() {
	case "identifier", "shorthand_property_identifier_pattern":
		return []*sitter.Node{pattern}
	case "pair_pattern":
		return jsBindingIdentifiers(pattern.ChildByFieldName("value"))
	case "assignment_pattern", "object_assignment_pattern":
		return jsBindingIdentifiers(pattern.ChildByFieldName("left"))
	case "rest_pattern":
		if pattern.NamedChildCount() > 0 {
			return jsBindingIdentifiers(pattern.NamedChild(0))
		}
	case "object_pattern", "array_pattern":
		var identifiers []*sitter.Node
		for i := 0; i < int(pattern.NamedChildCount()); i++ {
			identifiers = append(identifiers, jsBindingIdentifiers(pattern.NamedChild(i))...)
		}
		return identifiers
	}
	return nil
}

// addBinding records one name and its first available constructor evidence.
func (index *jsTypeIndex) addBinding(identifier, scope *sitter.Node, at uint32, typeName string) {
	if identifier == nil || scope == nil {
		return
	}
	name := strings.TrimSpace(identifier.Content(index.src))
	if name == "" {
		return
	}
	key := identifier.StartByte()
	index.byName[name] = append(index.byName[name], jsTypeBinding{
		name: name, key: key, scopeStart: scope.StartByte(), scopeEnd: scope.EndByte(),
	})
	index.events[key] = append(index.events[key], jsTypeEvent{at: at, typeName: typeName})
}

// addDeclaration records each binding and its direct constructor evidence.
func (index *jsTypeIndex) addDeclaration(node, scope *sitter.Node) {
	if scope == nil {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		declarator := node.NamedChild(i)
		if declarator == nil || declarator.Type() != "variable_declarator" {
			continue
		}
		nameNode := declarator.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		typeName := ""
		if nameNode.Type() == "identifier" {
			typeName = jsConstructorName(declarator.ChildByFieldName("value"), index.src)
		}
		for _, identifier := range jsBindingIdentifiers(nameNode) {
			index.addBinding(identifier, scope, declarator.EndByte(), typeName)
		}
	}
}

// jsConstructorName extracts only an explicit new-expression constructor name.
func jsConstructorName(node *sitter.Node, src []byte) string {
	if node == nil || node.Type() != "new_expression" {
		return ""
	}
	constructor := node.ChildByFieldName("constructor")
	if constructor == nil {
		return ""
	}
	return strings.TrimSpace(constructor.Content(src))
}

// collectAssignments updates the existing lexical binding when its value changes.
func (index *jsTypeIndex) collectAssignments(node *sitter.Node) {
	if node == nil {
		return
	}
	if node.Type() == "assignment_expression" {
		left := node.ChildByFieldName("left")
		if left != nil && left.Type() == "identifier" {
			if binding := index.resolve(left.Content(index.src), left); binding != nil {
				event := jsTypeEvent{at: node.EndByte(), typeName: jsConstructorName(node.ChildByFieldName("right"), index.src)}
				if arm, branch := jsContainingConditionalRegion(node); arm != nil {
					event.scopeStart, event.scopeEnd = arm.StartByte(), arm.EndByte()
					for current := branch; current != nil; {
						outerArm, outerBranch := jsContainingConditionalRegion(current)
						merge := jsTypeEvent{at: current.EndByte()}
						if outerArm != nil {
							merge.scopeStart, merge.scopeEnd = outerArm.StartByte(), outerArm.EndByte()
						}
						index.events[binding.key] = append(index.events[binding.key], merge)
						current = outerBranch
					}
					if arm.Type() == "switch_case" && arm.NamedChildCount() > 0 {
						last := arm.NamedChild(int(arm.NamedChildCount()) - 1)
						if last != nil && last.Type() != "break_statement" && last.Type() != "return_statement" && last.Type() != "throw_statement" {
							if next := jsNextSwitchArm(arm); next != nil {
								index.events[binding.key] = append(index.events[binding.key], jsTypeEvent{
									at: next.StartByte(), scopeStart: next.StartByte(), scopeEnd: next.EndByte(),
								})
							}
						}
					}
				}
				index.events[binding.key] = append(index.events[binding.key], event)
			}
		}
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		index.collectAssignments(node.NamedChild(i))
	}
}

// jsNextSwitchArm returns the following case that a prior arm may enter.
func jsNextSwitchArm(arm *sitter.Node) *sitter.Node {
	if arm == nil || arm.Parent() == nil {
		return nil
	}
	parent := arm.Parent()
	found := false
	for i := 0; i < int(parent.NamedChildCount()); i++ {
		child := parent.NamedChild(i)
		if child == nil {
			continue
		}
		if found && (child.Type() == "switch_case" || child.Type() == "switch_default") {
			return child
		}
		if child.StartByte() == arm.StartByte() && child.EndByte() == arm.EndByte() {
			found = true
		}
	}
	return nil
}

// jsContainingConditionalRegion locates the nearest optional control-flow region.
func jsContainingConditionalRegion(node *sitter.Node) (arm, branch *sitter.Node) {
	if node == nil {
		return nil, nil
	}
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "while_statement", "do_statement", "for_statement", "for_in_statement":
			return parent, parent
		case "switch_case", "switch_default":
			for owner := parent.Parent(); owner != nil; owner = owner.Parent() {
				if owner.Type() == "switch_statement" {
					return parent, owner
				}
			}
		}
		if parent.Type() != "if_statement" {
			continue
		}
		for _, field := range []string{"consequence", "alternative"} {
			candidate := parent.ChildByFieldName(field)
			if candidate != nil && node.StartByte() >= candidate.StartByte() && node.EndByte() <= candidate.EndByte() {
				return candidate, parent
			}
		}
	}
	return nil, nil
}

// resolve chooses the innermost lexical binding without crossing expired scopes.
func (index *jsTypeIndex) resolve(name string, use *sitter.Node) *jsTypeBinding {
	if index == nil || use == nil {
		return nil
	}
	position := use.StartByte()
	var best *jsTypeBinding
	for i := range index.byName[name] {
		candidate := &index.byName[name][i]
		if position < candidate.scopeStart || position >= candidate.scopeEnd {
			continue
		}
		if best == nil || candidate.scopeEnd-candidate.scopeStart < best.scopeEnd-best.scopeStart ||
			(candidate.scopeEnd-candidate.scopeStart == best.scopeEnd-best.scopeStart && candidate.key <= position && candidate.key > best.key) {
			best = candidate
		}
	}
	return best
}

// typeAt returns the latest constructor evidence visible at an expression position.
func (index *jsTypeIndex) typeAt(binding *jsTypeBinding, position uint32) string {
	if index == nil || binding == nil {
		return ""
	}
	var latest uint32
	var typeName string
	for _, event := range index.events[binding.key] {
		if event.scopeEnd > 0 && (position < event.scopeStart || position >= event.scopeEnd) {
			continue
		}
		if event.at <= position && event.at >= latest {
			latest, typeName = event.at, event.typeName
		}
	}
	return typeName
}

// exprType resolves an expression using lexical constructor and declared-field evidence.
func (index *jsTypeIndex) exprType(node *sitter.Node, ownerReceiver string, fields jsFieldInfoIndex) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "this":
		return ownerReceiver
	case "identifier":
		name := node.Content(index.src)
		if binding := index.resolve(name, node); binding != nil {
			return index.typeAt(binding, node.StartByte())
		}
		if index.classes[name] {
			return name
		}
	case "new_expression":
		return jsConstructorName(node, index.src)
	case "parenthesized_expression":
		if node.NamedChildCount() > 0 {
			return index.exprType(node.NamedChild(0), ownerReceiver, fields)
		}
	case "member_expression", "subscript_expression":
		receiver := index.exprType(node.ChildByFieldName("object"), ownerReceiver, fields)
		name := jsPropertyName(node, index.src)
		if receiver != "" && name != "" {
			return fields[receiver+"::"+name].fieldType
		}
	}
	return ""
}
