// Package lexical produces C# source-local declaration facts.
package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
)

type builder struct {
	*shared.Builder
	source            []byte
	writes            []pendingWrite
	namespacePaths    map[int]string
	declarationSpaces map[int]string
}

// Build records declarations independently of graph extraction and member resolution.
func Build(root *tsitter.Node, source []byte) *basetypes.LexicalSnapshot {
	start := basetypes.LexicalPosition{Line: 1, Column: 1}
	end := basetypes.LexicalPosition{Line: 1, Column: 2}
	if root != nil && root.EndByte() > 0 {
		end = position(root, true)
	}
	b := &builder{Builder: shared.NewBuilder(start, end), source: source, namespacePaths: map[int]string{1: ""}, declarationSpaces: make(map[int]string)}
	if root == nil || root.HasError() {
		b.Incomplete("incomplete C# syntax")
		return b.Snapshot
	}
	if root.EndByte() == 0 {
		return b.Snapshot
	}
	b.checkHiddenBoundaries(root)
	b.container(root, 1)
	b.shareNamespaceTypes()
	b.finishWrites()
	return b.Snapshot
}

// checkHiddenBoundaries checks headers that declaration-body traversal intentionally skips.
func (b *builder) checkHiddenBoundaries(node *tsitter.Node) {
	if strings.HasPrefix(node.Type(), "preproc_") || node.Type() == "constructor_initializer" {
		b.Incomplete("unsupported C# " + node.Type())
	}
	if node.Type() == "identifier" && (strings.HasPrefix(b.text(node), "@") || strings.Contains(b.text(node), "\\")) {
		b.Incomplete("unsupported C# escaped identifier")
	}
	if node.Type() == "parameter" && strings.Contains(b.text(node), "=") {
		b.Incomplete("unsupported C# default parameter environment")
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		b.checkHiddenBoundaries(node.NamedChild(i))
	}
}

// position adapts tree-sitter coordinates to the public source contract.
func position(node *tsitter.Node, end bool) basetypes.LexicalPosition {
	p := node.StartPoint()
	if end {
		p = node.EndPoint()
	}
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(p.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(p.Column)}
}

// scope creates a contained syntactic environment.
func (b *builder) scope(node *tsitter.Node, parent int, kind string) int {
	return b.AddScope(parent, kind, position(node, false), position(node, true))
}

// children preserves source order and delegates scope boundaries to visit.
func (b *builder) children(node *tsitter.Node, scope int) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		b.visit(node.NamedChild(i), scope)
	}
}

// visit separates declaration environments before collecting nested declarations.
func (b *builder) visit(node *tsitter.Node, scope int) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "class_declaration", "interface_declaration", "struct_declaration", "record_declaration", "enum_declaration":
		b.class(node, scope)
	case "property_declaration", "indexer_declaration", "event_declaration":
		b.property(node, scope)
	case "delegate_declaration":
		b.delegateType(node, scope)
	case "enum_member_declaration":
		b.bind(node.ChildByFieldName("name"), scope, bindingSpec{kind: basetypes.LexicalConstant, ready: true})
		b.visit(node.ChildByFieldName("value"), scope)
	case "method_declaration", "constructor_declaration", "local_function_statement", "lambda_expression", "anonymous_method_expression":
		b.callable(node, scope)
	case "block":
		b.children(node, b.scope(node, scope, basetypes.LexicalBlock))
	case "variable_declaration":
		b.variables(node, scope)
	case "namespace_declaration":
		body := node.ChildByFieldName("body")
		if body != nil {
			own := b.scope(node, scope, basetypes.LexicalPackage)
			b.namespacePaths[own] = b.qualifiedNamespace(scope, node)
			b.container(body, own)
		}
	case "type_parameter":
		b.bind(node.ChildByFieldName("name"), scope, bindingSpec{kind: basetypes.LexicalType, namespace: basetypes.LexicalNamespaceType, ready: true})
	case "for_statement", "using_statement", "catch_clause":
		b.children(node, b.scope(node, scope, basetypes.LexicalControl))
	case "catch_declaration":
		b.bind(node.ChildByFieldName("name"), scope, bindingSpec{kind: basetypes.LexicalParameter, typeName: b.text(node.ChildByFieldName("type")), ready: true})
	case "foreach_statement":
		b.foreach(node, scope)
	case "assignment_expression":
		b.children(node, scope)
		b.writes = append(b.writes, pendingWrite{node: node, scope: scope})
	case "declaration_expression":
		b.outVariable(node, scope)
	case "if_statement":
		b.patternIf(node, scope)
	case "using_directive":
		return
	case "extern_alias_directive", "file_scoped_namespace_declaration", "declaration_pattern", "var_pattern", "recursive_pattern", "query_expression", "switch_statement", "fixed_statement", "preproc_if", "tuple_pattern":
		b.Incomplete("unsupported C# " + node.Type())
	default:
		b.children(node, scope)
	}
}

// text safely reads an optional syntax field.
func (b *builder) text(node *tsitter.Node) string {
	if node == nil {
		return ""
	}
	return node.Content(b.source)
}
