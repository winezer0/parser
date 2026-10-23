// Package lexical adapts Python code blocks to shared lexical binding facts.
package lexical

import (
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	sitter "github.com/winezer0/parser/tsitter"
)

type builder struct {
	*shared.Builder
	src       []byte
	imports   []basetypes.ImportBindingFact
	redirects map[int]map[string]int
	writes    map[int]int
}

type walkState struct {
	scope int
	joins []*sitter.Node
}

// Build extracts file facts without executing Python or loading imported modules.
func Build(root *sitter.Node, src []byte, imports []basetypes.ImportBindingFact) *basetypes.LexicalSnapshot {
	start := basetypes.LexicalPosition{Line: 1, Column: 1}
	end := start
	for _, ch := range src {
		if ch == '\n' {
			end.Line++
			end.Column = 1
		} else {
			end.Column++
		}
	}
	if len(src) == 0 {
		end.Column++
	}
	b := &builder{Builder: shared.NewBuilder(start, end), src: src, imports: imports, redirects: make(map[int]map[string]int), writes: make(map[int]int)}
	if root == nil || root.HasError() {
		b.Incomplete("incomplete Python syntax")
		return b.Snapshot
	}
	b.directives(root, 1)
	b.collect(root, 1)
	b.walk(root, walkState{scope: 1})
	b.finish()
	return b.Snapshot
}

// position converts native syntax positions at the adapter boundary.
func position(node *sitter.Node, end bool) basetypes.LexicalPosition {
	p := node.StartPoint()
	if end {
		p = node.EndPoint()
	}
	return basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(p.Row), Column: basetypes.SourceColumnFromTreeSitterColumn(p.Column)}
}

// children visits direct named children without retaining syntax nodes in facts.
func children(node *sitter.Node, visit func(*sitter.Node)) {
	if node == nil {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		visit(node.NamedChild(i))
	}
}

// blockBoundary identifies independent Python symbol-classification units.
func blockBoundary(node *sitter.Node) bool {
	switch node.Type() {
	case "function_definition", "lambda", "class_definition", "list_comprehension", "set_comprehension", "dictionary_comprehension", "generator_expression":
		return true
	default:
		return false
	}
}

// targetScope applies a global/nonlocal directive to writes as well as reads.
func (b *builder) targetScope(scope int, name string) int {
	if target := b.redirects[scope][name]; target != 0 {
		return target
	}
	return scope
}

// declare preclassifies an occupied name independently of statement execution order.
func (b *builder) declare(name *sitter.Node, scope int, kind string) int {
	text := name.Content(b.src)
	target := b.targetScope(scope, text)
	fact := b.Snapshot.Scopes[target-1]
	initialized := fact.End
	index := b.AddBinding(basetypes.LexicalBindingFact{Name: text, ScopeID: target, Kind: kind, Declaration: position(name, false), VisibleFrom: fact.Start, InitializedAt: &initialized, FallbackOnUnbound: fact.Kind == basetypes.LexicalFile || fact.Kind == basetypes.LexicalClass})
	if target != scope {
		b.AddEvent(index, basetypes.LexicalBindingEvent{At: fact.Start, State: basetypes.LexicalUnknown})
	}
	return index
}

// finish marks only immutable direct function/import declarations as stable across callables.
func (b *builder) finish() {
	for i := range b.Snapshot.Bindings {
		binding := &b.Snapshot.Bindings[i]
		if b.writes[i] != 1 || len(binding.Events) != 1 {
			continue
		}
		event := binding.Events[0]
		if event.Kind == basetypes.LexicalFunction || event.Kind == basetypes.LexicalImport {
			binding.Kind = event.Kind
			binding.Declaration = event.Declaration
		}
		binding.Stable = event.State == basetypes.LexicalBound && (event.Kind == basetypes.LexicalFunction || event.Kind == basetypes.LexicalImport)
	}
}
