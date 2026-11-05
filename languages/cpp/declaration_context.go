package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	cpplexical "github.com/winezer0/parser/languages/cpp/lexical"
	sitter "github.com/winezer0/parser/tsitter"
)

// cppDeclarationContext projects authoritative declarations into their syntax.
type cppDeclarationContext struct {
	source []byte
	result *basetypes.ExtractionResult
	sites  map[basetypes.LexicalPosition]*sitter.Node
}

// newCppDeclarationContext indexes tokens without selecting declarations by name.
func newCppDeclarationContext(root *sitter.Node, source []byte, result *basetypes.ExtractionResult) *cppDeclarationContext {
	context := &cppDeclarationContext{source: source, result: result, sites: make(map[basetypes.LexicalPosition]*sitter.Node)}
	walkCppNodes(root, func(node *sitter.Node) bool {
		switch node.Type() {
		case "identifier", "type_identifier", "field_identifier", "operator_name", "destructor_name", "lambda_expression":
			context.sites[cpplexical.Position(node)] = node
		}
		return true
	})
	return context
}

// lookup applies only the shared lexical selection policy.
func (context *cppDeclarationContext) lookup(node *sitter.Node, name, namespace string) basetypes.LexicalLookup {
	unknown := basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	if context == nil || context.result == nil || context.result.LexicalIndex == nil || node == nil {
		return unknown
	}
	query, ok := context.result.LexicalIndex.(basetypes.LexicalNamespaceQuery)
	if !ok {
		return unknown
	}
	return query.LookupNamespace(strings.TrimPrefix(name, "::"), namespace, cpplexical.Position(node))
}

// selectedType interprets only syntax belonging to the selected name token.
func (context *cppDeclarationContext) selectedType(selected basetypes.LexicalLookup, depth int) string {
	if depth > 12 || selected.State != basetypes.LexicalBound {
		return ""
	}
	token := context.sites[selected.Binding.Declaration]
	if token == nil {
		return ""
	}
	for owner := token.Parent(); owner != nil; owner = owner.Parent() {
		switch owner.Type() {
		case "parameter_declaration", "optional_parameter_declaration", "declaration", "field_declaration", "for_range_loop":
			if typeNode := owner.ChildByFieldName("type"); typeNode != nil && typeNode.Content(context.source) == "auto" {
				return context.initializerValueType(token, owner, depth+1)
			}
			return context.declarationType(owner, depth)
		case "lambda_capture_initializer":
			return context.valueType(owner.ChildByFieldName("right"), depth+1)
		case "lambda_capture_specifier":
			outer := context.lookup(token, token.Content(context.source), "")
			if outer.Binding.Declaration == selected.Binding.Declaration {
				return ""
			}
			return context.selectedType(outer, depth+1)
		}
	}
	return ""
}

// cppIndirectDeclarator rejects an uninitialized pointer or reference as a receiver value.
func cppIndirectDeclarator(token *sitter.Node) bool {
	for node := token.Parent(); node != nil; node = node.Parent() {
		switch node.Type() {
		case "pointer_declarator", "reference_declarator":
			return true
		case "declaration", "parameter_declaration", "field_declaration":
			return false
		}
	}
	return false
}

// initializerValueType follows only the selected declarator's own initializer.
func (context *cppDeclarationContext) initializerValueType(token, owner *sitter.Node, depth int) string {
	for current := token; current != nil && !current.Equal(owner); current = current.Parent() {
		if current.Type() == "init_declarator" {
			return context.valueType(current.ChildByFieldName("value"), depth+1)
		}
	}
	return ""
}

// declarationType preserves type grammar while rejecting hidden or dependent types.
func (context *cppDeclarationContext) declarationType(owner *sitter.Node, depth int) string {
	typeNode := owner.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	if typeNode.Content(context.source) == "auto" {
		return ""
	}
	return context.typeReference(typeNode, depth+1)
}

// typeReference distinguishes elaborated lookup from ordinary type-name lookup.
func (context *cppDeclarationContext) typeReference(node *sitter.Node, depth int) string {
	if node == nil || depth > 12 {
		return ""
	}
	name := cppNormalizeTypeName(node.Content(context.source))
	namespace := ""
	switch node.Type() {
	case "primitive_type", "sized_type_specifier":
		return name
	case "template_type", "dependent_type":
		return ""
	case "struct_specifier", "class_specifier", "union_specifier", "enum_specifier":
		namespace = basetypes.LexicalNamespaceTag
		if token := node.ChildByFieldName("name"); token != nil {
			name = token.Content(context.source)
		}
	}
	selected := context.lookup(node, name, namespace)
	if selected.State == basetypes.LexicalAbsent {
		return name // External declarations require independent header/unit proof.
	}
	if selected.State != basetypes.LexicalBound || selected.Binding.Kind != basetypes.LexicalType {
		return ""
	}
	if context.uncertainType(selected.Binding.Declaration) {
		return ""
	}
	if token := context.sites[selected.Binding.Declaration]; token != nil {
		if owner := token.Parent(); owner != nil && (owner.Type() == "alias_declaration" || owner.Type() == "type_definition") {
			if target := owner.ChildByFieldName("type"); target != nil {
				return context.typeReference(target, depth+1)
			}
		}
	}
	return selected.Binding.TypeName
}

// uncertainType rejects class scopes whose inheritance or template environment is unresolved.
func (context *cppDeclarationContext) uncertainType(declaration basetypes.LexicalPosition) bool {
	token := context.sites[declaration]
	if token == nil || token.Parent() == nil || context.result.LexicalSnapshot == nil {
		return false
	}
	start := cpplexical.Position(token.Parent())
	for _, scope := range context.result.LexicalSnapshot.Scopes {
		if scope.Kind == basetypes.LexicalClass && scope.Start == start && scope.Dynamic {
			return true
		}
	}
	return false
}

// valueType resolves references through exact selected declarations.
func (context *cppDeclarationContext) valueType(node *sitter.Node, depth int) string {
	if node == nil || depth > 12 {
		return ""
	}
	switch node.Type() {
	case "this":
		selected := context.lookup(node, "this", "")
		if selected.State == basetypes.LexicalBound {
			return selected.Binding.TypeName
		}
	case "identifier":
		return context.selectedType(context.lookup(node, node.Content(context.source), ""), depth+1)
	case "parenthesized_expression", "pointer_expression":
		if node.NamedChildCount() == 1 {
			return context.valueType(node.NamedChild(0), depth+1)
		}
	case "new_expression":
		return context.typeReference(node.ChildByFieldName("type"), depth+1)
	case "field_expression":
		receiver := context.valueType(cppFieldExpressionReceiverNode(node), depth+1)
		fieldNode := node.ChildByFieldName("field")
		if fieldNode == nil {
			return ""
		}
		field := fieldNode.Content(context.source)
		index := (&CppHandler{}).buildCppFieldIndex(context.result)
		return context.graphDeclarationType(index[receiver+"::"+field].id, depth+1)
	case "call_expression":
		call := cppDeferredCall{name: cppCallName(node, context.source), node: node}
		if function := node.ChildByFieldName("function"); function != nil && function.Type() == "identifier" {
			selected := context.lookup(function, call.name, "")
			if selected.State == basetypes.LexicalBound && selected.Binding.Kind == basetypes.LexicalType {
				return context.typeReference(function, depth+1)
			}
		}
		_, receiver := context.callEvidence(call)
		if receiver != "" {
			index := (&CppHandler{}).buildCppMethodIndex(context.result)
			return context.graphDeclarationType(findCppMethodInfo(index, receiver, call.name, cppCallArity(node)).id, depth+1)
		}
	}
	return ""
}

// graphDeclarationType interprets the exact selected member's owning type syntax.
func (context *cppDeclarationContext) graphDeclarationType(id string, depth int) string {
	if id == "" || depth > 12 {
		return ""
	}
	for _, node := range context.result.Nodes {
		if node.ID != id {
			continue
		}
		token := context.sites[basetypes.LexicalPosition{Line: node.StartLine, Column: node.StartCol}]
		for owner := token; owner != nil; owner = owner.Parent() {
			switch owner.Type() {
			case "field_declaration", "function_definition", "declaration":
				return context.declarationType(owner, depth+1)
			}
		}
		return ""
	}
	return ""
}
