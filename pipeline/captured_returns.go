package pipeline

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
	"strings"
)

const returnedVariableSigil = "$"

// existingReturnedValue enriches the language-owned occurrence instead of emitting duplicate return proof.
func existingReturnedValue(result *basetypes.ExtractionResult, value returnedValue) *basetypes.Edge {
	line := basetypes.SourceLineFromTreeSitterRow(value.at.StartPoint().Row)
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeValueFlow || edge.From != value.source || edge.To != value.owner || edge.Line != line || edge.Meta[basetypes.MetaCallableCaptureInvocation] == true {
			continue
		}
		if position, ok := edge.Meta[basetypes.MetaReturnPosition].(int); ok && position != value.position {
			continue
		}
		return edge
	}
	return nil
}

// returnedBindingName normalizes only the grammar's variable sigil while keeping exact lexical spelling.
func returnedBindingName(name, binding string) bool {
	return name == binding || name == strings.TrimPrefix(binding, returnedVariableSigil)
}

// returnedLexicalLookup follows the language's value namespace without mixing method declarations.
func returnedLexicalLookup(index *lexical.Index, name string, at basetypes.LexicalPosition, language string) basetypes.LexicalLookup {
	if language == basetypes.LanguageJava {
		return index.LookupNamespace(name, basetypes.LexicalNamespaceValue, at)
	}
	return index.Lookup(name, at)
}

// normalizeReturnedCallableStorage replaces obsolete scalar identity at a proven callable return.
func normalizeReturnedCallableStorage(result *basetypes.ExtractionResult, owner, callable *basetypes.Node, binding basetypes.LexicalBindingFact, at *tsitter.Node) {
	line := basetypes.SourceLineFromTreeSitterRow(at.StartPoint().Row)
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindLocal || !returnedBindingName(node.Name, binding.Name) || !lexical.ContainsDeclaration(node, []basetypes.LexicalPosition{binding.Declaration}) {
			continue
		}
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeValueFlow && edge.From == node.ID && edge.To == owner.ID && edge.Line == line {
				edge.From = callable.ID
			}
		}
	}
}

// sameCapturedDeclaration reconciles structural and flow nodes at the same real declaration token.
func sameCapturedDeclaration(result *basetypes.ExtractionResult, left, right string) bool {
	if left == right {
		return true
	}
	var first, second *basetypes.Node
	for _, node := range result.Nodes {
		if node.ID == left {
			first = node
		}
		if node.ID == right {
			second = node
		}
	}
	return first != nil && second != nil && first.FilePath == second.FilePath && first.Name == second.Name &&
		first.StartLine > 0 && first.StartCol > 0 && first.StartLine == second.StartLine && first.StartCol == second.StartCol
}

// emitCapturedWriteReturns joins actual lexical write definitions for a deferred mutable capture.
func emitCapturedWriteReturns(em *tsemitter.NodeEmitter, value returnedValue, binding basetypes.LexicalBindingFact, syntax returnSyntaxContext) {
	positions := make([]basetypes.LexicalPosition, 0, len(binding.Events))
	for _, event := range binding.Events {
		positions = append(positions, event.Declaration, event.WriteTarget)
	}
	positions = append(positions, capturedAssignmentPositions(em, binding, syntax)...)
	for _, node := range em.Result.Nodes {
		if node.Kind != basetypes.KindLocal || !returnedBindingName(node.Name, binding.Name) || node.ID == value.source || !lexical.ContainsDeclaration(node, positions) {
			continue
		}
		if !sameCapturedStorageOwner(em.Result, value.source, node.ID) {
			continue
		}
		write := value
		write.source = node.ID
		emitReturnedValue(em, write)
	}
}

// capturedAssignmentPositions uses the shared assignment grammar and exact lexical storage identity.
func capturedAssignmentPositions(em *tsemitter.NodeEmitter, binding basetypes.LexicalBindingFact, syntax returnSyntaxContext) []basetypes.LexicalPosition {
	index, err := lexical.New(em.Result.LexicalSnapshot)
	if err != nil || index == nil || syntax.facts == nil {
		return nil
	}
	var positions []basetypes.LexicalPosition
	for _, node := range syntax.facts.All() {
		if !containsSyntaxKind(syntax.syntax.Assignments, node.Type()) {
			continue
		}
		left, _ := assignmentSyntaxValues(node, syntax.syntax, syntax.facts.Comments())
		for _, target := range left {
			positions = append(positions, capturedAssignmentTarget(index, target, binding, syntax)...)
		}
	}
	return positions
}

// capturedAssignmentTarget excludes shadowed and compound storage targets from scalar capture joins.
func capturedAssignmentTarget(index *lexical.Index, target *tsitter.Node, binding basetypes.LexicalBindingFact, syntax returnSyntaxContext) []basetypes.LexicalPosition {
	target = capturedAssignmentLeaf(target, syntax.syntax.DirectTargets)
	if target == nil || !containsSyntaxKind(syntax.syntax.DirectTargets, target.Type()) || target.Content(syntax.source) != binding.Name {
		return nil
	}
	at := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(target.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(target.StartPoint().Column)}
	selected := index.LookupNamespace(binding.Name, binding.Namespace, at)
	// Captures may copy the same declaration into a distinct lexical scope.
	// Exact declaration identity and the later graph ownership check remain authoritative.
	if selected.Dynamic || selected.Binding.Declaration != binding.Declaration {
		return nil
	}
	return []basetypes.LexicalPosition{at}
}

// capturedAssignmentLeaf unwraps only an identical-byte grammar wrapper around a direct target.
func capturedAssignmentLeaf(node *tsitter.Node, direct []string) *tsitter.Node {
	if node == nil || containsSyntaxKind(direct, node.Type()) || node.NamedChildCount() != 1 {
		return node
	}
	child := node.NamedChild(0)
	if child.StartByte() == node.StartByte() && child.EndByte() == node.EndByte() && containsSyntaxKind(direct, child.Type()) {
		return child
	}
	return node
}

// sameCapturedStorageOwner excludes shadow declarations in nested or unrelated callables.
func sameCapturedStorageOwner(result *basetypes.ExtractionResult, left, right string) bool {
	owners := make(map[string]bool)
	for _, edge := range result.Edges {
		if edge.From == left && (edge.Kind == basetypes.EdgeMemberOf || edge.Kind == basetypes.EdgeParamOf) {
			owners[edge.To] = true
		}
	}
	for _, edge := range result.Edges {
		if edge.From == right && edge.Kind == basetypes.EdgeMemberOf && owners[edge.To] {
			return true
		}
	}
	return false
}
