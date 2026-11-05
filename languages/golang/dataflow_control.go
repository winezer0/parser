package golang

import (
	"sort"

	sitter "github.com/winezer0/parser/tsitter"
)

const goControlLoop = "for_statement"

// walkConditional retains entry definitions when a branch or loop may execute zero times.
func (w *goFlowWalker) walkConditional(node *sitter.Node) {
	entry := map[string][]string{}
	for name, ids := range w.scope.bindings {
		entry[name] = append([]string(nil), ids...)
	}
	w.controlDepth++
	replay := node.Type() == goControlLoop && w.loopDepth == 0
	if node.Type() == goControlLoop {
		w.loopDepth++
		defer func() { w.loopDepth-- }()
	}
	w.walkConditionalPass(node, entry)
	if replay {
		// One additional source pass closes weak loop-carried operation edges without runtime unrolling.
		// Nested loops share the outer replay, keeping total AST work linear rather than exponential.
		w.walkConditionalPass(node, entry)
	}
	w.controlDepth--
	for name, ids := range entry {
		w.scope.bindings[name] = mergeGoDefinitions(ids, w.scope.bindings[name])
	}
}

// walkConditionalPass emits one source-anchored pass while preserving zero-execution entry definitions.
func (w *goFlowWalker) walkConditionalPass(node *sitter.Node, entry map[string][]string) {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		w.walk(node.NamedChild(i))
		for name, ids := range entry {
			entry[name] = mergeGoDefinitions(ids, w.scope.bindings[name])
		}
	}
}

// mergeGoDefinitions gives uncertain lexical definitions deterministic union semantics.
func mergeGoDefinitions(left, right []string) []string {
	seen := map[string]bool{}
	for _, id := range append(append([]string(nil), left...), right...) {
		seen[id] = true
	}
	result := make([]string, 0, len(seen))
	for id := range seen {
		result = append(result, id)
	}
	sort.Strings(result)
	return result
}
