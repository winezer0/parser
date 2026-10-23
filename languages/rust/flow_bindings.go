package rust

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// bindingKey selects one declaration slot while source-less helper tests may use names.
func (w *rsFlowWalker) bindingKey(node *tsitter.Node, declaration bool) string {
	if node == nil {
		return ""
	}
	if w.em == nil || w.em.Result.LexicalIndex == nil {
		return node.Content(w.src)
	}
	at := rustPosition(node)
	if !declaration {
		lookup := w.expressions.lookup(node.Content(w.src), "", node)
		if lookup.State != basetypes.LexicalBound && lookup.State != basetypes.LexicalUninitialized {
			return ""
		}
		at = lookup.Binding.Declaration
	}
	if at.Line == 0 {
		return ""
	}
	return fmt.Sprintf("%d:%d", at.Line, at.Column)
}

// flowCallTarget shares the structural call's lexical and typed dispatch decision.
func (w *rsFlowWalker) flowCallTarget(node *tsitter.Node) basetypes.ToNode {
	if w.em != nil && w.em.Result.LexicalIndex != nil {
		target, _ := w.expressions.callTarget(rustCallFromNode(node, w.src))
		return target
	}
	return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: rsCallTargetName(node, w.src), Language: basetypes.LanguageRust}
}

// rustParameterToken projects a single declared parameter pattern to its identifier.
func rustParameterToken(param *tsitter.Node) *tsitter.Node {
	if param == nil {
		return nil
	}
	pattern := param.ChildByFieldName("pattern")
	if pattern == nil {
		pattern = param
	}
	if pattern.Type() == "identifier" || pattern.Type() == "self" {
		return pattern
	}
	if pattern.Type() != "mut_pattern" && pattern.Type() != "reference_pattern" && pattern.Type() != "self_parameter" {
		return nil
	}
	for i := 0; i < int(pattern.NamedChildCount()); i++ {
		if token := rustParameterToken(pattern.NamedChild(i)); token != nil {
			return token
		}
	}
	return nil
}
