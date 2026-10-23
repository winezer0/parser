// Package lexical builds Java declaration and flow-scope facts without resolving members.
package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/java/syntax"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
)

type builder struct {
	*shared.Builder
	source []byte
}
type environment struct {
	scope  int
	member bool
}

// Build returns file-local facts; incomplete syntax never proves names absent.
func Build(root *tsitter.Node, source []byte) *basetypes.LexicalSnapshot {
	start, end := basetypes.LexicalPosition{Line: 1, Column: 1}, basetypes.LexicalPosition{Line: 1, Column: 2}
	if root != nil && root.EndByte() > 0 {
		end = position(root, true)
	}
	b := &builder{Builder: shared.NewBuilder(start, end), source: source}
	if root == nil || root.HasError() {
		b.Incomplete("incomplete Java syntax")
		return b.Snapshot
	}
	imports := b.AddScope(1, basetypes.LexicalBlock, start, end)
	b.imports(root, imports)
	file := b.AddScope(imports, basetypes.LexicalBlock, start, end)
	b.children(root, environment{scope: file})
	return b.Snapshot
}

// position converts tree-sitter positions only at this language adapter boundary.
func position(node *tsitter.Node, end bool) basetypes.LexicalPosition {
	p := node.StartPoint()
	if end {
		p = node.EndPoint()
	}
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(p.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(p.Column)}
}

// scope creates one syntactic environment contained by its lexical parent.
func (b *builder) scope(node *tsitter.Node, env environment, kind string) environment {
	return environment{scope: b.AddScope(env.scope, kind, position(node, false), position(node, true))}
}

// children visits named children in source order without flattening their scopes.
func (b *builder) children(node *tsitter.Node, env environment) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		b.visit(node.NamedChild(i), env)
	}
}

// visit dispatches declaration and control-flow boundaries before ordinary traversal.
func (b *builder) visit(node *tsitter.Node, env environment) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "import_declaration", "package_declaration":
		return
	case "class_declaration", "interface_declaration", "enum_declaration", "record_declaration", "annotation_type_declaration":
		b.class(node, env)
	case "method_declaration", "constructor_declaration", "compact_constructor_declaration":
		b.callable(node, env)
	case "lambda_expression":
		b.lambda(node, env)
	case "block", "constructor_body", "switch_block":
		b.block(node, b.scope(node, env, basetypes.LexicalBlock))
	case "field_declaration", "constant_declaration", "local_variable_declaration":
		b.variables(node, env)
	case "for_statement":
		b.checkPatternBoundary(node)
		b.children(node, b.scope(node, env, basetypes.LexicalControl))
	case "while_statement", "do_statement", "ternary_expression":
		b.checkPatternBoundary(node)
		b.children(node, env)
	case "enum_constant":
		b.bind(node.ChildByFieldName("name"), env, bindingSpec{namespace: basetypes.LexicalNamespaceValue, kind: basetypes.LexicalConstant})
		b.children(node, env)
	case "enhanced_for_statement":
		b.enhancedFor(node, env)
	case "try_with_resources_statement":
		b.resources(node, env)
	case "catch_clause":
		b.catch(node, env)
	case "if_statement":
		b.conditional(node, env)
	case "binary_expression", "unary_expression", "parenthesized_expression", "instanceof_expression":
		b.condition(node, env)
	case "record_pattern", "type_pattern":
		b.Incomplete("unsupported Java " + node.Type())
	case "assignment_expression":
		b.assignment(node, env)
	case "object_creation_expression":
		b.creation(node, env)
	default:
		b.children(node, env)
	}
}

// imports isolates wildcard uncertainty behind source-local declarations.
func (b *builder) imports(root *tsitter.Node, scope int) {
	seen := map[string]string{}
	for i := 0; i < int(root.NamedChildCount()); i++ {
		node := root.NamedChild(i)
		if node.Type() != "import_declaration" {
			continue
		}
		raw := node.Content(b.source)
		if strings.Contains(raw, "*") {
			b.Snapshot.Scopes[0].Dynamic = true
			continue
		}
		var name *tsitter.Node
		syntax.Walk(node, func(n *tsitter.Node) bool {
			if n.Type() == "identifier" {
				name = n
			}
			return true
		})
		if name == nil {
			b.Incomplete("missing Java import name")
			continue
		}
		key, target := name.Content(b.source), strings.Join(strings.Fields(raw), "")
		conflict := seen[key] != "" && seen[key] != target
		seen[key] = target
		ns := basetypes.LexicalNamespaceType
		if strings.HasPrefix(raw, "import static ") {
			ns = basetypes.LexicalNamespaceMethod
		}
		b.bind(name, environment{scope: scope}, bindingSpec{namespace: ns, kind: basetypes.LexicalImport})
		if ns == basetypes.LexicalNamespaceMethod {
			b.bind(name, environment{scope: scope}, bindingSpec{namespace: basetypes.LexicalNamespaceValue, kind: basetypes.LexicalImport})
			b.bind(name, environment{scope: scope}, bindingSpec{namespace: basetypes.LexicalNamespaceType, kind: basetypes.LexicalImport})
		}
		if conflict {
			b.conflictingImport(scope, key)
		}
	}
}

// conflictingImport clears certainty for every namespace occupied by ambiguous imports.
func (b *builder) conflictingImport(scope int, key string) {
	for _, namespace := range []string{basetypes.LexicalNamespaceValue, basetypes.LexicalNamespaceType, basetypes.LexicalNamespaceMethod} {
		if index, exists := b.BindingNamespace(scope, key, namespace); exists {
			b.Snapshot.Bindings[index].InitializedAt = nil
		}
	}
}

// checkPatternBoundary marks flow forms not yet expressible without guessing definite matches.
func (b *builder) checkPatternBoundary(node *tsitter.Node) {
	syntax.Walk(node, func(part *tsitter.Node) bool {
		if part.Type() == "instanceof_expression" && (part.ChildByFieldName("name") != nil || part.ChildByFieldName("pattern") != nil) {
			b.Incomplete("unsupported Java pattern flow in " + node.Type())
			return false
		}
		return true
	})
}
