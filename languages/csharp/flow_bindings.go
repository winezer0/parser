package csharp

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// lexicalContext returns the production expression authority; isolated helper tests may omit it.
func (w *csFlowWalker) lexicalContext() (csharpExpressionContext, bool) {
	if w.em == nil || w.em.Result == nil || w.em.Result.LexicalIndex == nil {
		return csharpExpressionContext{}, false
	}
	if w.expressions.sites == nil {
		w.expressions = newCSharpExpressionContext(w.src, w.em.Result, w.em.Root)
	}
	return w.expressions.forCaller(w.ownerID), true
}

// flowBindingKey keeps propagated values separate for each selected declaration.
func (w *csFlowWalker) flowBindingKey(node *tsitter.Node, name string, write bool) string {
	context, production := w.lexicalContext()
	if !production {
		return name
	}
	lookup := context.lookup(node, name, "")
	if lookup.State != basetypes.LexicalBound && (!write || (lookup.State != basetypes.LexicalUninitialized && !basetypes.HasLexicalStorageBinding(lookup))) {
		return ""
	}
	if lookup.Binding.Declaration.Line == 0 {
		return ""
	}
	return fmt.Sprintf("%d:%d", lookup.Binding.Declaration.Line, lookup.Binding.Declaration.Column)
}

// declarationFlowKey indexes declared slots before their body visibility starts.
func (w *csFlowWalker) declarationFlowKey(node *tsitter.Node, name string) string {
	if _, production := w.lexicalContext(); !production {
		return name
	}
	position := csharpSourcePosition(node)
	return fmt.Sprintf("%d:%d", position.Line, position.Column)
}

// selectedFlowSources projects the chosen lexical slot, never a same-spelling sibling.
func (w *csFlowWalker) selectedFlowSources(node *tsitter.Node, name string) []string {
	key := w.flowBindingKey(node, name, false)
	if key == "" {
		return nil
	}
	if sources, ok := w.scope.bindings[key]; ok {
		return append([]string(nil), sources...)
	}
	if context, production := w.lexicalContext(); production {
		lookup := context.lookup(node, name, "")
		if declaration := context.bindingGraphNode(lookup.Binding); declaration != nil {
			return []string{declaration.ID}
		}
	}
	return nil
}

// uncertainStorageArgument preserves a lexical reference whose runtime value changed conditionally.
func (w *csFlowWalker) uncertainStorageArgument(node *tsitter.Node) string {
	if node == nil || node.Type() != sourceAccessIdentifier {
		return ""
	}
	context, production := w.lexicalContext()
	if !production {
		return ""
	}
	lookup := context.lookup(node, node.Content(w.src), "")
	if lookup.State != basetypes.LexicalUnknown || !basetypes.HasLexicalStorageBinding(lookup) {
		return ""
	}
	return w.selectedFlowTarget(node, node.Content(w.src))
}

// selectedFlowTarget maps assignments back to their original declaration positions.
func (w *csFlowWalker) selectedFlowTarget(node *tsitter.Node, name string) string {
	key := w.flowBindingKey(node, name, true)
	if key == "" {
		return ""
	}
	if sources := w.scope.bindings[key]; len(sources) == 1 {
		return sources[0]
	}
	context, production := w.lexicalContext()
	if !production {
		position := csharpSourcePosition(node)
		return w.ensureLocalNode(name, position.Line, position.Column)
	}
	lookup := context.lookup(node, name, "")
	if lookup.Binding.Kind != basetypes.LexicalVariable {
		return ""
	}
	position := lookup.Binding.Declaration
	return w.ensureLocalNode(name, position.Line, position.Column)
}
