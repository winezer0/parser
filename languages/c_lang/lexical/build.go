package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
)

type builder struct {
	*shared.Builder
	source []byte
}

// Build produces C declaration facts without selecting graph targets or interpreting headers.
func Build(root *tsitter.Node, source []byte) *basetypes.LexicalSnapshot {
	if root == nil {
		b := shared.NewBuilder(basetypes.LexicalPosition{Line: 1, Column: 1}, basetypes.LexicalPosition{Line: 1, Column: 2})
		b.Incomplete("missing C syntax root")
		return b.Snapshot
	}
	start, end := position(root, false), position(root, true)
	if start == end {
		end.Column++
	}
	b := &builder{Builder: shared.NewBuilder(start, end), source: source}
	if root.HasError() {
		b.Snapshot.Complete = false
		b.Snapshot.Diagnostics = append(b.Snapshot.Diagnostics, "invalid C syntax")
	}
	b.children(root, 1)
	return b.Snapshot
}

// position converts syntax positions at the shared source boundary.
func position(node *tsitter.Node, end bool) basetypes.LexicalPosition {
	p := node.StartPoint()
	if end {
		p = node.EndPoint()
	}
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(p.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(p.Column)}
}

// text preserves source spelling without inventing names for missing syntax.
func (b *builder) text(node *tsitter.Node) string {
	if node == nil {
		return ""
	}
	return node.Content(b.source)
}

// scope records a syntax scope with the ordinary lexical lookup parent.
func (b *builder) scope(node *tsitter.Node, parent int, kind string) int {
	start, end := position(node, false), position(node, true)
	physical := parent
	for _, candidate := range b.Snapshot.Scopes {
		if !shared.Before(start, candidate.Start) && !shared.Before(candidate.End, end) {
			physical = candidate.ID
		}
	}
	id := b.AddScope(physical, kind, start, end)
	if physical != parent {
		b.Snapshot.Scopes[id-1].LookupParentID = &parent
	}
	return id
}

// children traverses each grammar child once in its explicit environment.
func (b *builder) children(node *tsitter.Node, scope int) {
	if node == nil {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		b.visit(node.NamedChild(i), scope)
	}
}

// visit dispatches only constructs that change names, scope, or preprocessing evidence.
func (b *builder) visit(node *tsitter.Node, scope int) {
	if node == nil {
		return
	}
	switch node.Type() {
	case cCallableAssignment:
		b.callableAssignment(node, scope)
	case "function_definition":
		b.function(node, scope)
	case "declaration", "type_definition":
		b.declaration(node, scope)
	case "compound_statement", "for_statement":
		b.children(node, b.scope(node, scope, basetypes.LexicalBlock))
	case "struct_specifier", "union_specifier", "enum_specifier":
		b.tag(node, scope)
	case "labeled_statement":
		b.label(node, scope)
		b.children(node, scope)
	case "preproc_def", "preproc_function_def":
		b.macro(node, scope)
	case "preproc_if", "preproc_ifdef", "preproc_else", "preproc_elif":
		b.uncertain(node, scope)
	default:
		b.children(node, scope)
	}
}

// add retains ordered redeclarations as explicit facts rather than selecting a winner locally.
func (b *builder) add(fact basetypes.LexicalBindingFact) {
	b.Snapshot.Bindings = append(b.Snapshot.Bindings, fact)
}

// binding installs a declaration after its complete declarator and before its initializer.
func (b *builder) binding(kind, namespace string, node, visible *tsitter.Node, scope int) basetypes.LexicalBindingFact {
	return basetypes.LexicalBindingFact{Name: b.text(node), Kind: kind, Namespace: namespace, ScopeID: scope, Declaration: position(node, false), VisibleFrom: position(visible, true), Ordered: true, Stable: true}
}

// DeclaratorIdentifier follows only the owning declarator branch, excluding parameter and array-size names.
func DeclaratorIdentifier(node *tsitter.Node) *tsitter.Node {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier", "field_identifier", "type_identifier":
		return node
	}
	if child := node.ChildByFieldName("declarator"); child != nil {
		return DeclaratorIdentifier(child)
	}
	if node.Type() == "parenthesized_declarator" && node.NamedChildCount() > 0 {
		return DeclaratorIdentifier(node.NamedChild(0))
	}
	return nil
}

// declarationType preserves the source base type for the language adapter's declarator analysis.
func (b *builder) declarationType(node *tsitter.Node) string {
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return ""
	}
	if name := typeNode.ChildByFieldName("name"); name != nil {
		return b.text(name)
	}
	return strings.TrimSpace(b.text(typeNode))
}
