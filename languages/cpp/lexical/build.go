package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
)

type builder struct {
	*shared.Builder
	source      []byte
	paths       map[int]string
	classes     map[int]bool
	completions map[int][]int
	namespaces  map[string][]int
	imports     []usingInput
}

// Build produces C++ facts independently of C name lookup or graph dispatch.
func Build(root *tsitter.Node, source []byte) *basetypes.LexicalSnapshot {
	start, end := basetypes.LexicalPosition{Line: 1, Column: 1}, basetypes.LexicalPosition{Line: 1, Column: 2}
	if root != nil {
		start, end = Position(root), endPosition(root)
		if start == end {
			end.Column++
		}
	}
	b := &builder{Builder: shared.NewBuilder(start, end), source: source, paths: map[int]string{}, classes: map[int]bool{}, completions: map[int][]int{}, namespaces: map[string][]int{}}
	if root == nil {
		b.Incomplete("missing C++ syntax root")
		return b.Snapshot
	}
	if root.HasError() {
		b.Incomplete("invalid C++ syntax")
	}
	b.children(root, 1)
	b.completeClasses()
	b.completeImports()
	return b.Snapshot
}

// Position converts the exact syntax occurrence to public one-based coordinates.
func Position(node *tsitter.Node) basetypes.LexicalPosition {
	point := node.StartPoint()
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(point.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(point.Column)}
}

// endPosition converts the exclusive grammar end at the source boundary.
func endPosition(node *tsitter.Node) basetypes.LexicalPosition {
	point := node.EndPoint()
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(point.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(point.Column)}
}

// text reads a proven source span without substituting missing identifiers.
func (b *builder) text(node *tsitter.Node) string {
	if node == nil {
		return ""
	}
	return node.Content(b.source)
}

// children visits each declaration in source order within its explicit scope.
func (b *builder) children(node *tsitter.Node, scope int) {
	if node == nil {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		b.visit(node.NamedChild(i), scope)
	}
}

// scope separates physical nesting from explicit name lookup ancestry.
func (b *builder) scope(node *tsitter.Node, parent int, kind string) int {
	own := b.AddScope(parent, kind, Position(node), endPosition(node))
	b.Snapshot.Scopes[own-1].Dynamic = b.Snapshot.Scopes[parent-1].Dynamic
	return own
}

// visit dispatches C++ declarations and unsupported dynamic boundaries.
func (b *builder) visit(node *tsitter.Node, scope int) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "namespace_definition":
		b.namespace(node, scope)
	case "namespace_alias_definition":
		b.namespaceAlias(node, scope)
	case "using_declaration":
		b.using(node, scope)
	case "class_specifier", "struct_specifier", "union_specifier":
		b.class(node, scope)
	case "enum_specifier":
		b.enumeration(node, scope)
	case "alias_declaration", "type_definition":
		b.alias(node, scope)
	case "function_definition":
		b.function(node, scope)
	case "declaration", "field_declaration":
		b.declaration(node, scope)
	case "lambda_expression":
		b.lambda(node, scope)
	case "compound_statement", "for_statement", "if_statement", "switch_statement", "while_statement", "catch_clause":
		b.children(node, b.scope(node, scope, basetypes.LexicalBlock))
	case "for_range_loop":
		b.rangeLoop(node, scope)
	case "template_declaration":
		b.template(node, scope)
	case "preproc_def", "preproc_function_def":
		b.macro(node, scope)
	case "preproc_if", "preproc_ifdef", "preproc_else", "preproc_elif":
		b.uncertain(node, scope)
	default:
		b.children(node, scope)
	}
}

// lookup reuses the shared query for producer-side aliases and capture evidence.
func (b *builder) lookup(name, namespace string, site *tsitter.Node) basetypes.LexicalLookup {
	index, err := shared.New(b.Snapshot)
	if err != nil {
		b.Incomplete("invalid intermediate C++ facts")
		return basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	}
	return index.LookupNamespace(name, namespace, Position(site))
}

// path retrieves the nearest declared namespace or class identity.
func (b *builder) path(scope int) string {
	for scope != 0 {
		if value, ok := b.paths[scope]; ok {
			return value
		}
		scope = b.Snapshot.Scopes[scope-1].ParentID
	}
	return ""
}

// qualified appends a source spelling to its lexical namespace or class path.
func (b *builder) qualified(scope int, name string) string {
	if strings.Contains(name, "::") {
		return strings.TrimPrefix(name, "::")
	}
	if outer := b.path(scope); outer != "" {
		return outer + "::" + name
	}
	return name
}
