package php

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

type phpExpressionContext struct {
	source     []byte
	result     *basetypes.ExtractionResult
	sites      map[basetypes.LexicalPosition]*tsitter.Node
	properties []phpPropertyScope
}

// newPHPExpressionContext indexes syntax tokens for exact declaration projection only.
func newPHPExpressionContext(source []byte, result *basetypes.ExtractionResult, root *tsitter.Node) *phpExpressionContext {
	context := &phpExpressionContext{source: source, result: result, sites: map[basetypes.LexicalPosition]*tsitter.Node{}}
	walkPhpNodes(root, func(node *tsitter.Node) bool {
		if node.Type() == "variable_name" || node.Type() == "name" {
			context.sites[phpPosition(node)] = node
		}
		return true
	})
	phpCollectPropertyScopes(root, source, context)
	return context
}

// phpPosition converts an exact syntax occurrence to the shared source contract.
func phpPosition(node *tsitter.Node) basetypes.LexicalPosition {
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)}
}

// lookup delegates every declaration selection to the shared lexical query.
func (context *phpExpressionContext) lookup(name, namespace string, site *tsitter.Node) basetypes.LexicalLookup {
	if context == nil || context.result == nil || site == nil {
		return basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	}
	query, ok := context.result.LexicalIndex.(basetypes.LexicalNamespaceQuery)
	if !ok {
		return basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	}
	return query.LookupNamespace(name, namespace, phpPosition(site))
}

// namespaceAt returns the source namespace environment containing one occurrence.
func (context *phpExpressionContext) namespaceAt(site *tsitter.Node) string {
	if site == nil {
		return ""
	}
	for node := site; node != nil; node = node.Parent() {
		if node.Type() == "namespace_definition" {
			if name := node.ChildByFieldName("name"); name != nil {
				return strings.ToLower(name.Content(context.source))
			}
			return ""
		}
		if node.Parent() != nil && node.Parent().Type() == "program" {
			for previous := node.PrevNamedSibling(); previous != nil; previous = previous.PrevNamedSibling() {
				if previous.Type() == "namespace_definition" && previous.ChildByFieldName("body") == nil {
					if name := previous.ChildByFieldName("name"); name != nil {
						return strings.ToLower(name.Content(context.source))
					}
					return ""
				}
			}
		}
	}
	return ""
}

// typeReference interprets a type spelling only after querying its exact category and environment.
func (context *phpExpressionContext) typeReference(raw string, site *tsitter.Node) string {
	raw = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "?"))
	if raw == "" || strings.ContainsAny(raw, "|&$") {
		return ""
	}
	if strings.HasPrefix(raw, "\\") {
		return strings.ToLower(strings.TrimPrefix(raw, "\\"))
	}
	parts := strings.Split(raw, "\\")
	if strings.EqualFold(parts[0], "namespace") {
		return strings.Trim(context.namespaceAt(site)+"\\"+strings.Join(parts[1:], "\\"), "\\")
	}
	lookup := context.lookup(strings.ToLower(parts[0]), basetypes.LexicalNamespaceType, site)
	if lookup.State == basetypes.LexicalUnknown || lookup.State == basetypes.LexicalUninitialized {
		return ""
	}
	if lookup.State == basetypes.LexicalBound {
		if lookup.Binding.TypeName == "" {
			return ""
		}
		parts[0] = lookup.Binding.TypeName
		return strings.ToLower(strings.Join(parts, "\\"))
	}
	return strings.ToLower(strings.Trim(context.namespaceAt(site)+"\\"+raw, "\\"))
}

// lookupAt projects the type of the uniquely selected variable slot.
func (context *phpExpressionContext) lookupAt(name string, site *tsitter.Node) string {
	lookup := context.lookup(name, "", site)
	if lookup.State != basetypes.LexicalBound {
		return ""
	}
	if lookup.Binding.Implicit {
		// Implicit receiver bindings already carry a canonical class identity,
		// unlike type spellings parsed from source that need namespace lookup.
		return strings.ToLower(strings.Trim(strings.TrimSpace(lookup.Binding.TypeName), "\\"))
	}
	return context.typeReference(lookup.Binding.TypeName, site)
}

// valueType keeps syntax inference separate from declaration selection.
func (context *phpExpressionContext) valueType(node *tsitter.Node) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "variable_name":
		return context.lookupAt(node.Content(context.source), node)
	case "object_creation_expression":
		return context.typeReference(extractPHPNewClassName(node, context.source), node)
	case "parenthesized_expression":
		return context.valueType(node.NamedChild(0))
	case "member_access_expression", "nullsafe_member_access_expression":
		return context.typeReference(context.propertyAt(node), node)
	}
	return ""
}

// propertyAt projects property evidence from the exact enclosing container syntax.
func (context *phpExpressionContext) propertyAt(site *tsitter.Node) string {
	name := phpThisPropertyName(site, context.source)
	if name == "" {
		return ""
	}
	if context.lookup("$this", "", site).State != basetypes.LexicalBound {
		return ""
	}
	for owner := site.Parent(); owner != nil; owner = owner.Parent() {
		if !phpIsPropertyContainer(owner) {
			continue
		}
		for _, scope := range context.properties {
			if scope.owner != nil && scope.owner.Equal(owner) {
				value, _ := scope.lookup(name)
				return value
			}
		}
		return ""
	}
	return ""
}

// graphDeclaration joins an exact selected source token with its graph declaration metadata.
func (context *phpExpressionContext) graphDeclaration(binding basetypes.LexicalBindingFact) string {
	want := fmt.Sprintf("%d:%d", binding.Declaration.Line, binding.Declaration.Column)
	selected := ""
	for _, node := range context.result.Nodes {
		if node.Kind == basetypes.KindField {
			continue
		}
		if node.Meta[basetypes.MetaLexicalDeclaration] != want {
			continue
		}
		if selected != "" && selected != node.ID {
			return ""
		}
		selected = node.ID
	}
	return selected
}

// phpStampDeclaration attaches the exact declaration token without changing graph identity.
func phpStampDeclaration(meta map[string]any, at basetypes.LexicalPosition) {
	if at.Line > 0 {
		meta[basetypes.MetaLexicalDeclaration] = fmt.Sprintf("%d:%d", at.Line, at.Column)
	}
}

// stampDeclarations joins syntax declarations by their exact spans and preserves qualified identity.
func (context *phpExpressionContext) stampDeclarations(root *tsitter.Node) {
	declarations := map[basetypes.LexicalPosition]*tsitter.Node{}
	walkPhpNodes(root, func(node *tsitter.Node) bool {
		if node.Type() == "property_element" || node.Type() == "property_promotion_parameter" {
			if name := node.ChildByFieldName("name"); name != nil {
				declarations[phpPosition(node)] = name
			}
		}
		if name := node.ChildByFieldName("name"); name != nil && (phpIsTypeScope(node) || phpIsPropertyContainer(node) || phpIsParameterNode(node) || node.Type() == "interface_declaration") {
			declarations[phpPosition(node)] = name
		}
		return true
	})
	for _, node := range context.result.Nodes {
		site := declarations[basetypes.LexicalPosition{Line: node.StartLine, Column: node.StartCol}]
		if site == nil {
			continue
		}
		if node.Meta == nil {
			node.Meta = map[string]any{}
		}
		phpStampDeclaration(node.Meta, phpPosition(site))
		if node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindType || node.Kind == basetypes.KindInterface {
			node.QualName = strings.ToLower(strings.Trim(context.namespaceAt(site)+"\\"+node.Name, "\\"))
		}
		if node.Kind == basetypes.KindMethod || node.Kind == basetypes.KindField {
			node.TypeName = context.typeReference(node.TypeName, site)
			node.QualName = node.TypeName + "." + strings.ToLower(node.Name)
			if fieldType, ok := node.Meta[basetypes.MetaFieldType].(string); ok {
				node.Meta[basetypes.MetaFieldType] = context.typeReference(fieldType, site)
			}
		}
	}
	context.resolveQualifiedTypeEdges()
}

// uniqueQualifiedType rejects duplicate source type evidence instead of choosing by iteration order.
func (context *phpExpressionContext) uniqueQualifiedType(target basetypes.ToNode) *basetypes.Node {
	var selected *basetypes.Node
	for _, candidate := range context.result.Nodes {
		if candidate.Kind != target.NodeKind || candidate.QualName != target.QualName {
			continue
		}
		if selected != nil {
			return nil
		}
		selected = candidate
	}
	return selected
}
