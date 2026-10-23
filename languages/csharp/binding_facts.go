package csharp

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/csharp/syntax"
	"github.com/winezer0/parser/tsitter"
)

// csharpExpressionContext projects selected lexical declarations into expression evidence.
type csharpExpressionContext struct {
	src       []byte
	result    *basetypes.ExtractionResult
	callerID  string
	methods   csharpMethodInfoIndex
	fields    csharpFieldInfoIndex
	sites     map[basetypes.LexicalPosition]*tsitter.Node
	resolving map[basetypes.LexicalPosition]bool
	owners    csharpFunctionBodyIndex
}

// newCSharpExpressionContext indexes exact syntax locations without selecting names.
func newCSharpExpressionContext(src []byte, emResult *basetypes.ExtractionResult, root *tsitter.Node) csharpExpressionContext {
	context := csharpExpressionContext{src: src, result: emResult, methods: buildCSharpMethodInfoIndex(emResult), fields: buildCSharpFieldInfoIndex(emResult), sites: make(map[basetypes.LexicalPosition]*tsitter.Node), resolving: make(map[basetypes.LexicalPosition]bool)}
	syntax.Walk(root, func(node *tsitter.Node) bool {
		if node.Type() == "identifier" || node.Type() == "implicit_parameter" {
			context.sites[csharpSourcePosition(node)] = node
		}
		return true
	})
	return context
}

// csharpSourcePosition converts syntax coordinates at the public boundary.
func csharpSourcePosition(node *tsitter.Node) basetypes.LexicalPosition {
	point := node.StartPoint()
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(point.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(point.Column)}
}

// lookup delegates all occupancy and visibility decisions to the shared lexical query.
func (context csharpExpressionContext) lookup(node *tsitter.Node, name, namespace string) basetypes.LexicalLookup {
	if context.result == nil || node == nil {
		return basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	}
	query, ok := context.result.LexicalIndex.(basetypes.LexicalNamespaceQuery)
	if !ok {
		return basetypes.LexicalLookup{State: basetypes.LexicalUnknown}
	}
	return query.LookupNamespace(name, namespace, csharpSourcePosition(node))
}

// bindingType uses only the exact declaration already chosen by the lexical query.
func (context csharpExpressionContext) bindingType(binding basetypes.LexicalBindingFact) string {
	if binding.TypeName != "" && binding.TypeName != "var" {
		return context.typeReference(binding.TypeName, context.sites[binding.Declaration])
	}
	site := context.sites[binding.Declaration]
	if site == nil || context.resolving[binding.Declaration] {
		return ""
	}
	declaration := site.Parent()
	if declaration == nil || declaration.Type() != "variable_declarator" {
		return ""
	}
	context.resolving[binding.Declaration] = true
	defer delete(context.resolving, binding.Declaration)
	for i := 0; i < int(declaration.NamedChildCount()); i++ {
		child := declaration.NamedChild(i)
		if child.StartByte() > site.EndByte() {
			return context.valueType(child)
		}
	}
	return ""
}

// typeReference resolves aliases in the declaration's own type namespace.
func (context csharpExpressionContext) typeReference(raw string, site *tsitter.Node) string {
	name := normalizeCSharpTypeName(raw)
	if name == "" || name == "var" || name == "dynamic" {
		return ""
	}
	lookup := context.lookup(site, name, basetypes.LexicalNamespaceType)
	if lookup.State != basetypes.LexicalBound && lookup.Binding.Name != "" {
		return ""
	}
	if lookup.State == basetypes.LexicalBound && lookup.Binding.Kind == basetypes.LexicalType && lookup.Binding.TypeName == "" {
		return ""
	}
	if lookup.State == basetypes.LexicalBound && lookup.Binding.Kind == basetypes.LexicalImport {
		name = normalizeCSharpTypeName(lookup.Binding.TypeName)
	}
	if context.ambiguousSourceType(name) {
		return ""
	}
	// Explicit type syntax remains typed evidence even for external namespaces.
	return name
}

// ambiguousSourceType prevents spelling-based indexes from choosing another container.
func (context csharpExpressionContext) ambiguousSourceType(name string) bool {
	if context.result == nil {
		return false
	}
	selected := ""
	for _, node := range context.result.Nodes {
		if node.Kind != basetypes.KindType && node.Kind != basetypes.KindInterface {
			continue
		}
		if node.Name != name {
			continue
		}
		if selected != "" && selected != node.ID {
			return true
		}
		selected = node.ID
	}
	return false
}

// receiverType refuses raw-qualifier fallbacks for occupied or unknown names.
func (context csharpExpressionContext) receiverType(receiver string, node *tsitter.Node) string {
	receiver = strings.TrimSpace(receiver)
	if receiver == "" || receiver == "this" {
		name := csharpCallerReceiverType(context.callerID, context.result)
		if context.ambiguousSourceType(name) {
			return ""
		}
		return name
	}
	if receiver == "base" {
		return ""
	}
	lookup := context.lookup(node, receiver, "")
	if lookup.State != basetypes.LexicalBound {
		return ""
	}
	return context.bindingType(lookup.Binding)
}

// stampAliasEvidence records canonical import identity only for a selected alias.
func (context csharpExpressionContext) stampAliasEvidence(meta map[string]any, site *tsitter.Node, name string) {
	if meta == nil {
		return
	}
	declared := false
	if context.result != nil && context.result.LexicalSnapshot != nil {
		for _, binding := range context.result.LexicalSnapshot.Bindings {
			if binding.Name == name && binding.Kind == basetypes.LexicalImport {
				declared = true
			}
		}
	}
	if !declared {
		return
	}
	lookup := context.lookup(site, name, "")
	if lookup.State == basetypes.LexicalBound && lookup.Binding.Kind == basetypes.LexicalImport {
		meta[basetypes.MetaImportLocalName] = name
		return
	}
	meta[basetypes.MetaImportLocalName] = ""
}

// stampLexicalEvidence preserves lookup state and exact token identity for resolvers.
func (context csharpExpressionContext) stampLexicalEvidence(meta map[string]any, site *tsitter.Node, name string) {
	if meta == nil || site == nil {
		return
	}
	lookup := context.lookup(site, name, "")
	if name == "this" && context.ambiguousSourceType(csharpCallerReceiverType(context.callerID, context.result)) {
		lookup.State = basetypes.LexicalUnknown
	}
	if lookup.State == basetypes.LexicalBound && lookup.Binding.TypeName != "" && context.bindingType(lookup.Binding) == "" {
		lookup.State = basetypes.LexicalUnknown
	}
	meta[basetypes.MetaLexicalState] = lookup.State
	meta[basetypes.MetaLexicalName] = name
	if lookup.Binding.Declaration.Line > 0 {
		meta[basetypes.MetaLexicalDeclaration] = fmt.Sprintf("%d:%d", lookup.Binding.Declaration.Line, lookup.Binding.Declaration.Column)
	}
}

// bindingGraphNode maps exact token identity to an already extracted declaration.
func (context csharpExpressionContext) bindingGraphNode(binding basetypes.LexicalBindingFact) *basetypes.Node {
	if context.result == nil {
		return nil
	}
	identity := fmt.Sprintf("%d:%d", binding.Declaration.Line, binding.Declaration.Column)
	for _, node := range context.result.Nodes {
		if node != nil && node.Name == binding.Name && node.Meta[basetypes.MetaLexicalDeclaration] == identity {
			return node
		}
	}
	return nil
}

// selectedCallableID checks arity only inside the selected declaration's overload set.
func (context csharpExpressionContext) selectedCallableID(binding basetypes.LexicalBindingFact, arity *basetypes.ArityRange) string {
	if context.result == nil || arity == nil {
		return ""
	}
	positions := append([]basetypes.LexicalPosition{binding.Declaration}, binding.AdditionalDeclarations...)
	selected := ""
	for _, position := range positions {
		fact := binding
		fact.Declaration = position
		node := context.bindingGraphNode(fact)
		if node == nil {
			return ""
		}
		if (node.Kind != basetypes.KindMethod && node.Kind != basetypes.KindFunction) || node.ArgCount == nil || !node.ArgCount.Intersects(*arity) {
			continue
		}
		if selected != "" && selected != node.ID {
			return ""
		}
		selected = node.ID
	}
	return selected
}
