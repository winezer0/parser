package c_lang

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// cDeclarationKey preserves the exact declaration token in graph metadata.
func cDeclarationKey(node *tsitter.Node) string {
	if node == nil {
		return ""
	}
	at := cPosition(node)
	return fmt.Sprintf("%d:%d", at.Line, at.Column)
}

// cStampDeclaration attaches syntax identity without selecting a declaration by spelling.
func cStampDeclaration(meta map[string]any, token *tsitter.Node) {
	if token != nil {
		meta[basetypes.MetaLexicalDeclaration] = cDeclarationKey(token)
	}
}

// cCallBinding selects the ordinary identifier slot before considering callable semantics.
func cCallBinding(result *basetypes.ExtractionResult, call *tsitter.Node, name string) (basetypes.ToNode, map[string]any) {
	to := basetypes.ToNode{Name: name, Language: basetypes.LanguageC, NodeKind: basetypes.KindFunction, ArgCount: cCallArgCount(call)}
	meta := map[string]any{basetypes.MetaLexicalName: name, basetypes.MetaLexicalNamespace: "", basetypes.MetaLexicalState: basetypes.LexicalUnknown}
	if result == nil || result.LexicalIndex == nil || call == nil {
		return to, meta
	}
	lookup := result.LexicalIndex.Lookup(name, cPosition(call))
	meta[basetypes.MetaLexicalState] = lookup.State
	if function := call.ChildByFieldName("function"); function == nil || function.Type() != "identifier" {
		meta[basetypes.MetaLexicalState] = basetypes.LexicalUnknown
		return to, meta
	}
	if lookup.State != basetypes.LexicalBound {
		return to, meta
	}
	if lookup.Binding.Kind != basetypes.LexicalFunction {
		meta[basetypes.MetaLexicalState] = basetypes.LexicalUnknown
		return to, meta
	}
	if selected := cSelectedFunction(result, lookup.Binding); selected != nil {
		to = basetypes.ToNodeFromID(selected.ID)
		to.ArgCount = cCallArgCount(call)
	} else {
		meta[basetypes.MetaLexicalState] = basetypes.LexicalUnknown
	}
	return to, meta
}

// cSelectedFunction joins one exact lexical function declaration with its graph node.
func cSelectedFunction(result *basetypes.ExtractionResult, binding basetypes.LexicalBindingFact) *basetypes.Node {
	key := fmt.Sprintf("%d:%d", binding.Declaration.Line, binding.Declaration.Column)
	var selected *basetypes.Node
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindFunction || node.Meta[basetypes.MetaLexicalDeclaration] != key {
			continue
		}
		if selected != nil && selected.ID != node.ID {
			return nil
		}
		selected = node
	}
	return selected
}

// cFunctionValue selects an actual function reference without interpreting a variable as its name.
func cFunctionValue(result *basetypes.ExtractionResult, node *tsitter.Node, name string) *basetypes.Node {
	if result == nil || result.LexicalIndex == nil || node == nil {
		return nil
	}
	selected := result.LexicalIndex.Lookup(name, cPosition(node))
	if selected.State != basetypes.LexicalBound || selected.Dynamic || selected.Binding.Kind != basetypes.LexicalFunction {
		return nil
	}
	return cSelectedFunction(result, selected.Binding)
}
