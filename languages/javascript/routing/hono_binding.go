package routing

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/imports"
	"github.com/winezer0/parser/languages/langutils/jsts"
	"github.com/winezer0/parser/modelutils/lexical"
	sitter "github.com/winezer0/parser/tsitter"
)

const (
	honoConstructorName = "Hono"
	honoBindingDepth    = 32
)

type honoBindings struct {
	source       []byte
	query        basetypes.LexicalQuery
	imports      []basetypes.ImportBindingFact
	declarations map[basetypes.LexicalPosition]*sitter.Node
}

// newHonoBindings indexes declaration syntax while leaving visibility to the shared lexical query.
func newHonoBindings(index *basetypes.SyntaxFacts, source []byte, result *basetypes.ExtractionResult) honoBindings {
	bindings := honoBindings{source: source, query: result.LexicalIndex, imports: result.ImportBindingFacts,
		declarations: make(map[basetypes.LexicalPosition]*sitter.Node)}
	for _, declaration := range index.Nodes("variable_declarator") {
		name := declaration.ChildByFieldName("name")
		if name != nil && name.Type() == "identifier" {
			bindings.declarations[honoPosition(name, false)] = declaration
		}
	}
	return bindings
}

// receiver resolves direct instances and immutable value aliases at their actual evaluation sites.
func (bindings honoBindings) receiver(node *sitter.Node, depth int) bool {
	if node == nil || node.Type() != "identifier" || depth >= honoBindingDepth {
		return false
	}
	selected := jsts.LexicalAt(bindings.query, node, node.Content(bindings.source))
	if selected.State != basetypes.LexicalBound || selected.Dynamic {
		return false
	}
	declaration := bindings.declarations[selected.Binding.Declaration]
	if declaration == nil || !honoInitializationUnchanged(selected, declaration, node) {
		return false
	}
	value := declaration.ChildByFieldName("value")
	if value == nil {
		return false
	}
	if value.Type() == "identifier" {
		return bindings.receiver(value, depth+1)
	}
	if value.Type() != "new_expression" {
		return false
	}
	return bindings.constructor(value.ChildByFieldName("constructor"))
}

// constructor requires a visible parser-owned named or namespace import from Hono.
func (bindings honoBindings) constructor(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	name := node
	namespace := false
	if node.Type() == "member_expression" {
		name = node.ChildByFieldName("object")
		property := node.ChildByFieldName("property")
		if property == nil || property.Content(bindings.source) != honoConstructorName {
			return false
		}
		namespace = true
	}
	if name == nil || name.Type() != "identifier" {
		return false
	}
	local := name.Content(bindings.source)
	if !jsts.LexicalImportVisible(bindings.query, name, local) {
		return false
	}
	imported, unique := imports.UniqueImportBindingForLocalName(bindings.imports, local)
	if !unique || imported.ImportPath != basetypes.FrameworkHono {
		return false
	}
	if namespace {
		return imported.BindingKind == basetypes.ImportBindingKindNamespace
	}
	return imported.ImportedName == honoConstructorName
}

// honoInitializationUnchanged excludes writes and uncertain deferred captures after construction.
func honoInitializationUnchanged(selected basetypes.LexicalLookup, declaration, use *sitter.Node) bool {
	end, at := honoPosition(declaration, true), honoPosition(use, false)
	for _, event := range selected.Binding.Events {
		if lexical.Before(end, event.At) && (selected.Deferred || !lexical.Before(at, event.At)) {
			return false
		}
	}
	return !selected.Binding.DeferredWrite
}

// honoPosition converts syntax coordinates at the shared parser boundary.
func honoPosition(node *sitter.Node, end bool) basetypes.LexicalPosition {
	point := node.StartPoint()
	if end {
		point = node.EndPoint()
	}
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(point.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(point.Column)}
}
