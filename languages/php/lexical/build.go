// Package lexical produces PHP name facts independently of graph dispatch.
package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
)

type builder struct {
	*shared.Builder
	source       []byte
	namespaces   map[int]string
	environments map[int]int
	returnTypes  map[basetypes.LexicalPosition]string
}

// Build records PHP lexical categories, execution boundaries, and exact source declarations.
func Build(root *tsitter.Node, source []byte) *basetypes.LexicalSnapshot {
	start, end := basetypes.LexicalPosition{Line: 1, Column: 1}, basetypes.LexicalPosition{Line: 1, Column: 2}
	if root != nil && root.EndByte() > 0 {
		end = position(root, true)
	}
	b := &builder{Builder: shared.NewBuilder(start, end), source: source, namespaces: map[int]string{1: ""}, environments: map[int]int{1: 1}, returnTypes: map[basetypes.LexicalPosition]string{}}
	if root == nil || root.HasError() {
		b.Incomplete("incomplete PHP syntax")
		return b.Snapshot
	}
	b.superglobals(1)
	b.program(root)
	return b.Snapshot
}

// position converts protocol coordinates once at the syntax boundary.
func position(node *tsitter.Node, end bool) basetypes.LexicalPosition {
	p := node.StartPoint()
	if end {
		p = node.EndPoint()
	}
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(p.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(p.Column)}
}

// text preserves source spelling for variables and constants.
func (b *builder) text(node *tsitter.Node) string {
	if node == nil {
		return ""
	}
	return node.Content(b.source)
}

// scope records physical containment separately from name lookup inheritance.
func (b *builder) scope(node *tsitter.Node, parent int, kind string) int {
	id := b.AddScope(parent, kind, position(node, false), position(node, true))
	b.namespaces[id], b.environments[id] = b.namespaces[parent], b.environments[parent]
	return id
}

// program groups semicolon namespace regions without overlapping adjacent environments.
func (b *builder) program(root *tsitter.Node) {
	active := 1
	regions := map[uint32]int{}
	for i := 0; i < int(root.NamedChildCount()); i++ {
		node := root.NamedChild(i)
		if node.Type() == "namespace_definition" {
			active = b.namespace(node, root, i)
			if node.ChildByFieldName("body") != nil {
				regions[node.StartByte()] = active
				active = 1
				continue
			}
		}
		regions[node.StartByte()] = active
	}
	for i := 0; i < int(root.NamedChildCount()); i++ {
		node := root.NamedChild(i)
		b.items(node, regions[node.StartByte()])
	}
	for i := 0; i < int(root.NamedChildCount()); i++ {
		node := root.NamedChild(i)
		if node.Type() == "namespace_definition" {
			b.children(node.ChildByFieldName("body"), regions[node.StartByte()])
			continue
		}
		b.visit(node, regions[node.StartByte()])
	}
}

// namespace creates a distinct import environment for each namespace declaration region.
func (b *builder) namespace(node, root *tsitter.Node, index int) int {
	end := position(node, true)
	if node.ChildByFieldName("body") == nil {
		end = position(root, true)
		for i := index + 1; i < int(root.NamedChildCount()); i++ {
			next := root.NamedChild(i)
			if next.Type() == "namespace_definition" {
				end = position(next, false)
				break
			}
		}
	}
	id := b.AddScope(1, basetypes.LexicalPackage, position(node, false), end)
	zero := 0
	b.Snapshot.Scopes[id-1].LookupParentID = &zero
	b.namespaces[id] = strings.Trim(b.text(node.ChildByFieldName("name")), "\\")
	b.environments[id] = id
	return id
}

// children traverses syntax without inventing PHP block variable scopes.
func (b *builder) children(node *tsitter.Node, scope int) {
	if node == nil {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		b.visit(node.NamedChild(i), scope)
	}
}

// visit delegates only constructs that change the lexical environment or execution state.
func (b *builder) visit(node *tsitter.Node, scope int) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "function_definition", "method_declaration", "anonymous_function", "arrow_function":
		b.callable(node, scope)
	case "class_declaration", "interface_declaration", "trait_declaration", "enum_declaration":
		b.class(node, scope)
	case "namespace_use_declaration":
		return
	case "assignment_expression", "augmented_assignment_expression":
		b.assignment(node, scope)
	case "binary_expression":
		b.children(node, scope)
		if operator := node.ChildByFieldName("operator"); operator != nil {
			switch b.text(operator) {
			case "&&", "||", "and", "or", "??":
				b.unknownWrites(node.ChildByFieldName("right"), scope, position(node, true))
			}
		}
	case "if_statement", "while_statement", "do_statement", "for_statement", "foreach_statement", "try_statement", "switch_statement", "match_expression":
		b.control(node, scope)
	case "global_declaration":
		b.global(node, scope)
	case "static_variable_declaration":
		b.static(node, scope)
	case "dynamic_variable_name":
		b.boundary(scope, "dynamic PHP variable name")
	case "include_expression", "include_once_expression", "require_expression", "require_once_expression":
		b.boundary(scope, "PHP include may introduce names")
	default:
		b.children(node, scope)
	}
}

// boundary persists unsupported name effects as uncertainty rather than absence.
func (b *builder) boundary(scope int, reason string) {
	b.Snapshot.Scopes[scope-1].Dynamic = true
	b.Snapshot.Diagnostics = append(b.Snapshot.Diagnostics, reason)
}

// lookup reuses the shared authority even while facts are being produced.
func (b *builder) lookup(name, namespace string, node *tsitter.Node) basetypes.LexicalLookup {
	query, err := shared.New(b.Snapshot)
	if err != nil {
		return basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	}
	return query.LookupNamespace(name, namespace, position(node, false))
}
