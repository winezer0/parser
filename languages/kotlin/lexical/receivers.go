package lexical

import (
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
)

// hasReceiverDeclaration includes extension property accessors in their receiver environment.
func hasReceiverDeclaration(node *tsitter.Node) bool {
	if node.ChildByFieldName("receiver") != nil {
		return true
	}
	parent := node.Parent()
	if parent != nil && parent.Type() == "property_declaration" {
		return parent.ChildByFieldName("receiver") != nil
	}
	if node.Type() != "getter" && node.Type() != "setter" {
		return false
	}
	for previous := node.PrevNamedSibling(); previous != nil; previous = previous.PrevNamedSibling() {
		switch previous.Type() {
		case "getter", "setter", "line_comment", "multiline_comment":
			continue
		default:
			return previous.Type() == "property_declaration" && previous.ChildByFieldName("receiver") != nil
		}
	}
	return false
}

// receiverBoundary prevents unresolved implicit receiver members from proving a bare name absent.
func (b *builder) receiverBoundary(node *tsitter.Node, parent int) int {
	scope := b.AddScope(parent, basetypes.LexicalBlock, position(node, false), position(node, true))
	b.Snapshot.Scopes[scope-1].Dynamic = true
	return scope
}

// possibleReceiverLambda recognizes contextual lambda expressions whose expected receiver is unresolved.
func possibleReceiverLambda(node *tsitter.Node) bool {
	for current := node; current.Parent() != nil; current = current.Parent() {
		parent := current.Parent()
		switch parent.Type() {
		case "call_expression", "value_argument":
			return true
		case "property_declaration":
			return receiverFunctionType(child(parent, "variable_declaration"))
		case "class_parameter":
			return receiverFunctionType(parent)
		case "function_value_parameters":
			previous := current.PrevNamedSibling()
			return previous != nil && previous.Type() == "parameter" && receiverFunctionType(previous)
		case "statements", "function_body", "class_body", "source_file":
			return false
		}
	}
	return false
}

// receiverFunctionType unwraps only the declared function type's nullable or parenthesized shell.
func receiverFunctionType(declaration *tsitter.Node) bool {
	typ := declaredTypeNode(declaration)
	for typ != nil {
		switch typ.Type() {
		case "function_type":
			return typ.ChildByFieldName("receiver") != nil
		case "nullable_type", "parenthesized_type", "not_nullable_type":
			typ = typ.NamedChild(0)
		default:
			return false
		}
	}
	return false
}

// receiverLambdaParent projects visible outer locals ahead of an uncertain implicit receiver.
func (b *builder) receiverLambdaParent(node *tsitter.Node, env environment) int {
	var locals []int
	for id := env.scope; id != 0; {
		scope := b.Snapshot.Scopes[id-1]
		if scope.Kind == basetypes.LexicalClass || scope.Kind == basetypes.LexicalPackage || scope.Dynamic {
			break
		}
		locals = append(locals, id)
		id = scope.ParentID
		if scope.LookupParentID != nil {
			id = *scope.LookupParentID
		}
	}
	parent := b.receiverBoundary(node, env.scope)
	for i := len(locals) - 1; i >= 0; i-- {
		projected := b.AddScope(parent, basetypes.LexicalBlock, position(node, false), position(node, true))
		b.projectLocals(locals[i], projected, position(node, false))
		parent = projected
	}
	return parent
}

// projectLocals preserves actual declaration identities while adapting their evaluation range.
func (b *builder) projectLocals(original, projected int, start basetypes.LexicalPosition) {
	bindings := append([]basetypes.LexicalBindingFact(nil), b.Snapshot.Bindings...)
	for _, binding := range bindings {
		if binding.ScopeID != original || binding.Kind == basetypes.LexicalImport || binding.Ordered && shared.Before(start, binding.VisibleFrom) {
			continue
		}
		binding.ScopeID = projected
		binding.VisibleFrom = start
		b.AddBinding(binding)
	}
}
