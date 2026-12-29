package rust

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// rustExpressionContext projects only declarations selected by the shared query.
type rustExpressionContext struct {
	source    []byte
	result    *basetypes.ExtractionResult
	sites     map[basetypes.LexicalPosition]*tsitter.Node
	resolving map[basetypes.LexicalPosition]bool
	methods   rustMethodIndex
}

// newRustExpressionContext builds an exact-token projection without name selection.
func newRustExpressionContext(source []byte, result *basetypes.ExtractionResult, root *tsitter.Node) rustExpressionContext {
	context := rustExpressionContext{source: source, result: result, sites: make(map[basetypes.LexicalPosition]*tsitter.Node), resolving: make(map[basetypes.LexicalPosition]bool)}
	context.methods = (&RustHandler{}).buildRustMethodIndex(result)
	walkRustNodes(root, func(node *tsitter.Node) bool {
		if node.Type() == "identifier" || node.Type() == "type_identifier" || node.Type() == "self" || node.Type() == "shorthand_field_identifier" {
			context.sites[rustPosition(node)] = node
		}
		return true
	})
	return context
}

// stampDeclarations joins graph spans to syntax starts, never to a name search.
func (context rustExpressionContext) stampDeclarations(root *tsitter.Node) {
	names := make(map[basetypes.LexicalPosition]*tsitter.Node)
	walkRustNodes(root, func(node *tsitter.Node) bool {
		name := node.ChildByFieldName("name")
		if node.Type() == "parameter" {
			name = rustParameterToken(node)
		}
		if name != nil {
			names[rustPosition(node)] = name
		}
		return true
	})
	for _, node := range context.result.Nodes {
		if name := names[basetypes.LexicalPosition{Line: node.StartLine, Column: node.StartCol}]; name != nil && name.Content(context.source) == node.Name {
			if node.Meta == nil {
				node.Meta = make(map[string]any)
			}
			rustStampDeclaration(node.Meta, name)
		}
	}
}

// rustPosition converts an exact token start to the public coordinate contract.
func rustPosition(node *tsitter.Node) basetypes.LexicalPosition {
	p := node.StartPoint()
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(p.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(p.Column)}
}

// lookup delegates name occupancy and visibility to the canonical index.
func (context rustExpressionContext) lookup(name, namespace string, site *tsitter.Node) basetypes.LexicalLookup {
	if context.result == nil || site == nil {
		return basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	}
	query, ok := context.result.LexicalIndex.(basetypes.LexicalNamespaceQuery)
	if !ok {
		return basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	}
	return query.LookupNamespace(name, namespace, rustPosition(site))
}

// typeReference proves local type occupancy before retaining explicit external type syntax.
func (context rustExpressionContext) typeReference(raw string, site *tsitter.Node) string {
	name := normalizeRustTypeName(raw)
	if name == "" || strings.Contains(name, "fn(") {
		return ""
	}
	head := strings.Split(stripRustGenericArgs(name), "::")[0]
	lookup := context.lookup(head, basetypes.LexicalNamespaceType, site)
	if lookup.State == basetypes.LexicalUnknown || lookup.State == basetypes.LexicalUninitialized {
		return ""
	}
	if lookup.State == basetypes.LexicalBound {
		if lookup.Binding.TypeName == "" {
			return ""
		}
		if lookup.Binding.Kind == basetypes.LexicalImport {
			name = lookup.Binding.TypeName + strings.TrimPrefix(name, head)
		}
		if head == "Self" {
			name = lookup.Binding.TypeName
		}
	}
	if context.ambiguousType(resolveRustTypeForMembers(name)) {
		return ""
	}
	return name
}

// ambiguousType protects spelling-based member dispatch from distinct source containers.
func (context rustExpressionContext) ambiguousType(name string) bool {
	if context.result == nil {
		return false
	}
	selected := ""
	for _, node := range context.result.Nodes {
		if (node.Kind != basetypes.KindType && node.Kind != basetypes.KindInterface) || node.Name != name || node.Meta[basetypes.MetaLexicalDeclaration] == nil {
			continue
		}
		if selected != "" && selected != node.ID {
			return true
		}
		selected = node.ID
	}
	return false
}

// bindingType uses the exact selected declaration's annotation or initializer only.
func (context rustExpressionContext) bindingType(binding basetypes.LexicalBindingFact) string {
	site := context.sites[binding.Declaration]
	if binding.TypeName != "" {
		return context.typeReference(binding.TypeName, site)
	}
	if site == nil || context.resolving[binding.Declaration] {
		return ""
	}
	parent := site.Parent()
	if parent == nil || parent.Type() != "let_declaration" {
		return ""
	}
	context.resolving[binding.Declaration] = true
	defer delete(context.resolving, binding.Declaration)
	return context.valueType(parent.ChildByFieldName("value"))
}

// valueType combines selected name evidence with expression syntax and member semantics.
func (context rustExpressionContext) valueType(node *tsitter.Node) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "identifier", "self":
		lookup := context.lookup(node.Content(context.source), "", node)
		if lookup.State == basetypes.LexicalBound {
			return context.bindingType(lookup.Binding)
		}
	case "struct_expression":
		if name := node.ChildByFieldName("name"); name != nil {
			return context.typeReference(name.Content(context.source), node)
		}
	case "reference_expression", "parenthesized_expression", "await_expression", "try_expression", "unary_expression":
		return context.valueType(node.NamedChild(0))
	case "type_cast_expression":
		if t := node.ChildByFieldName("type"); t != nil {
			return context.typeReference(t.Content(context.source), t)
		}
	case "field_expression":
		receiver, field := node.ChildByFieldName("value"), node.ChildByFieldName("field")
		if receiver == nil || field == nil {
			return ""
		}
		owner := context.memberReceiver(context.valueType(receiver), field.Content(context.source), false, receiver)
		id := (&RustHandler{}).findRustFieldNodeID(context.result, owner, field.Content(context.source))
		for _, candidate := range context.result.Nodes {
			if candidate.ID == id {
				raw, _ := candidate.Meta[basetypes.MetaFieldType].(string)
				return context.typeReference(raw, node)
			}
		}
	case "call_expression":
		target, meta := context.callTarget(rustCallFromNode(node, context.source))
		for _, candidate := range context.result.Nodes {
			if candidate.ID == target.ID {
				raw, _ := candidate.Meta[basetypes.MetaReturnType].(string)
				return context.typeReference(raw, node)
			}
		}
		if meta[basetypes.MetaLexicalState] == basetypes.LexicalBound {
			return rustCatalogCallType(node, target)
		}
	}
	return ""
}

// graphDeclaration maps a selected token to one existing graph declaration.
func (context rustExpressionContext) graphDeclaration(binding basetypes.LexicalBindingFact) string {
	identity := fmt.Sprintf("%d:%d", binding.Declaration.Line, binding.Declaration.Column)
	selected := ""
	for _, node := range context.result.Nodes {
		if node.Name == binding.Name && node.Meta[basetypes.MetaLexicalDeclaration] == identity {
			if selected != "" && selected != node.ID {
				return ""
			}
			selected = node.ID
		}
	}
	return selected
}

// rustStampDeclaration persists exact name-token identity on graph declarations.
func rustStampDeclaration(meta map[string]any, name *tsitter.Node) {
	if name != nil {
		at := rustPosition(name)
		meta[basetypes.MetaLexicalDeclaration] = fmt.Sprintf("%d:%d", at.Line, at.Column)
	}
}
