package pipeline

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

const callableDeclarationPosition = "%d:%d"

type returnedValue struct {
	source, owner string
	at            *tsitter.Node
	position      int
	candidate     bool
}

type returnSyntaxContext struct {
	source []byte
	syntax SourceBindingSyntax
	facts  *basetypes.SyntaxFacts
	full   bool
}

// emitReturnedCallableValues preserves literal callable identity at grammar-owned return slots.
func emitReturnedCallableValues(handler NodeHandler, source []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx, full bool) {
	provider, ok := handler.(SourceBindingSyntaxProvider)
	owners := returnedCallableGrammar(handler)
	if !ok || len(owners) == 0 || em.Root == nil {
		return
	}
	syntax := provider.SourceBindingSyntax()
	facts := ctx.GetSyntaxFacts(em.Root)
	comments := facts.Comments()
	for _, operation := range facts.All() {
		implicit := syntaxImplicitReturn(operation, syntax)
		if !implicit && (!containsSyntaxKind(syntax.Returns, operation.Type()) || !syntaxReturnAllowed(operation, syntax)) {
			continue
		}
		owner := operationOwner(operation, source, SourceOperationSyntax{Callables: owners})
		target := callableWithinSyntax(em.Result.Nodes, owner)
		if target == nil || full && !ctx.ShouldRunFullValueFlow(target.ID) {
			continue
		}
		values := syntaxValues(operation, syntax.Lists, comments)
		if implicit {
			values = []*tsitter.Node{operation}
		}
		for position, value := range values {
			value = syntaxTransparentValue(value, syntax, comments)
			emitCallableReturnSlot(em, target, value, position)
			if value != nil && containsSyntaxKind(syntax.DirectTargets, value.Type()) {
				emitNamedReturnValue(em, target, value, position, returnSyntaxContext{source: source, syntax: syntax, facts: facts, full: full})
			}
		}
	}
}

// returnedCallableGrammar uses the same callable-boundary authority as source operations.
func returnedCallableGrammar(handler NodeHandler) []string {
	if provider, ok := handler.(SourceCallableSyntaxProvider); ok {
		return provider.SourceCallableSyntax()
	}
	if provider, ok := handler.(SourceOperationSyntaxProvider); ok {
		return provider.SourceOperationSyntax().Callables
	}
	return nil
}

// callableWithinSyntax selects the outer declaration within the grammar-owned callable range.
func callableWithinSyntax(nodes []*basetypes.Node, syntax basetypes.SyntaxFact) *basetypes.Node {
	var selected *basetypes.Node
	for _, node := range nodes {
		if node == nil || !callableReturnKind(node.Kind) || node.StartLine < syntax.StartLine || node.StartLine > syntax.EndLine {
			continue
		}
		if canonical, _ := node.Meta[basetypes.MetaCanonicalCallableID].(string); canonical != "" {
			continue
		}
		if !callableDeclarationWithin(node, syntax) {
			continue
		}
		if selected == nil || node.StartLine < selected.StartLine || node.StartLine == selected.StartLine && node.StartCol < selected.StartCol {
			selected = node
		}
	}
	return selected
}

// callableDeclarationWithin uses the exact lexical token when a producer has no start column.
func callableDeclarationWithin(node *basetypes.Node, syntax basetypes.SyntaxFact) bool {
	line, column := node.StartLine, node.StartCol
	if column <= 0 {
		identity, _ := node.Meta[basetypes.MetaLexicalDeclaration].(string)
		count, err := fmt.Sscanf(identity, callableDeclarationPosition, &line, &column)
		if err != nil || count != 2 || column <= 0 {
			return false
		}
	}
	return line >= syntax.StartLine && line <= syntax.EndLine &&
		(line != syntax.StartLine || column >= syntax.StartCol) &&
		(line != syntax.EndLine || column < syntax.EndCol)
}

// emitNamedReturnValue resolves a direct returned name through the immutable lexical authority.
func emitNamedReturnValue(em *tsemitter.NodeEmitter, owner *basetypes.Node, value *tsitter.Node, position int, syntax returnSyntaxContext) {
	index, err := lexical.New(em.Result.LexicalSnapshot)
	if err != nil || index == nil {
		return
	}
	lookup := returnedLexicalLookup(index, value.Content(syntax.source), basetypes.LexicalPosition{
		Line:   basetypes.SourceLineFromTreeSitterRow(value.StartPoint().Row),
		Column: basetypes.SourceColumnFromTreeSitterColumn(value.StartPoint().Column),
	}, owner.Language)
	candidate := !lookup.Dynamic && lookup.Binding.Name != "" && (lookup.State == basetypes.LexicalUnknown || lookup.Deferred && lookup.State == basetypes.LexicalBound)
	if lookup.Dynamic || !candidate && (lookup.State != basetypes.LexicalBound || lookup.Deferred) {
		return
	}
	if at := lookup.Binding.CallableDeclaration; at != nil && !candidate {
		if callable := callableAtSyntax(em.Result.Nodes, at.Line, at.Column); callable != nil {
			normalizeReturnedCallableStorage(em.Result, owner, callable, lookup.Binding, value)
			emitReturnedValue(em, returnedValue{source: callable.ID, owner: owner.ID, at: value, position: position})
		}
		return
	}
	for _, node := range em.Result.Nodes {
		if !syntax.full && !callableReturnKind(node.Kind) {
			continue
		}
		if namedReturnKind(node.Kind, lookup.Binding.Kind) && returnedBindingName(node.Name, lookup.Binding.Name) && (lexical.ContainsDeclaration(node, []basetypes.LexicalPosition{lookup.Binding.Declaration}) || recordedCapturedReturn(em.Result, owner, node.ID)) && capturedReturnSource(em.Result, node, owner) {
			candidate = candidate || !lookup.Binding.Stable && recordedCapturedReturn(em.Result, owner, node.ID)
			emitReturnedValue(em, returnedValue{source: node.ID, owner: owner.ID, at: value, position: position, candidate: candidate})
			if candidate {
				emitCapturedWriteReturns(em, returnedValue{source: node.ID, owner: owner.ID, at: value, position: position, candidate: true}, lookup.Binding, syntax)
			}
		}
	}
}

// recordedCapturedReturn requires actual parser capture evidence for a deferred scalar declaration.
func recordedCapturedReturn(result *basetypes.ExtractionResult, owner *basetypes.Node, source string) bool {
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCaptures || !sameCapturedDeclaration(result, edge.To, source) {
			continue
		}
		if edge.From == owner.ID {
			return true
		}
		for _, node := range result.Nodes {
			if node.ID == edge.From && node.Kind == basetypes.KindClosure && node.StartLine == owner.StartLine && node.StartCol == owner.StartCol && owner.StartCol > 0 {
				return true
			}
		}
	}
	return false
}

// namedReturnKind preserves executable and scalar return identities in their lexical namespace.
func namedReturnKind(node basetypes.NodeKind, binding string) bool {
	if binding == basetypes.LexicalFunction {
		return node == basetypes.KindFunction || node == basetypes.KindMethod
	}
	return node == basetypes.KindParam || node == basetypes.KindLocal
}

// capturedReturnSource leaves ordinary scalar returns to the existing reaching-definition analysis.
func capturedReturnSource(result *basetypes.ExtractionResult, source, owner *basetypes.Node) bool {
	if callableReturnKind(source.Kind) {
		return true
	}
	for _, edge := range result.Edges {
		if edge.From == source.ID && (edge.Kind == basetypes.EdgeParamOf || edge.Kind == basetypes.EdgeMemberOf) {
			return edge.To != owner.ID
		}
	}
	return false
}

// callableAtSyntax selects one canonical callable by its exact source start.
func callableAtSyntax(nodes []*basetypes.Node, line, column int) *basetypes.Node {
	var selected *basetypes.Node
	for _, node := range nodes {
		if node == nil || node.StartLine != line || node.StartCol != column || !callableReturnKind(node.Kind) {
			continue
		}
		if canonical, _ := node.Meta[basetypes.MetaCanonicalCallableID].(string); canonical != "" {
			continue
		}
		if selected != nil && selected.ID != node.ID {
			return nil
		}
		selected = node
	}
	return selected
}

// callableReturnKind restricts value identity to actual executable declarations.
func callableReturnKind(kind basetypes.NodeKind) bool {
	return kind == basetypes.KindClosure || kind == basetypes.KindFunction || kind == basetypes.KindMethod
}

// emitCallableReturnSlot emits an exact literal-to-owner value relation without entering its body.
func emitCallableReturnSlot(em *tsemitter.NodeEmitter, owner *basetypes.Node, value *tsitter.Node, position int) {
	if value == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(value.StartPoint().Row)
	column := basetypes.SourceColumnFromTreeSitterColumn(value.StartPoint().Column)
	callable := callableAtSyntax(em.Result.Nodes, line, column)
	if callable == nil || callable.ID == owner.ID {
		return
	}
	// A postfix await or invocation may share its start with a literal but returns its result.
	if callable.EndLine != basetypes.SourceLineFromTreeSitterRow(value.EndPoint().Row) || callable.EndCol != basetypes.SourceColumnFromTreeSitterColumn(value.EndPoint().Column) {
		return
	}
	emitReturnedValue(em, returnedValue{source: callable.ID, owner: owner.ID, at: value, position: position})
}

// emitReturnedValue owns source-anchored return slots and deferred capture classification.
func emitReturnedValue(em *tsemitter.NodeEmitter, value returnedValue) {
	meta := map[string]any{basetypes.MetaReturnPosition: value.position}
	if value.candidate {
		meta[basetypes.MetaValueProof] = basetypes.ValueProofCandidate
		meta[basetypes.MetaValueAssumption] = basetypes.ValueAssumptionDeferredCapture
	}
	if existing := existingReturnedValue(em.Result, value); existing != nil {
		if existing.Meta == nil {
			existing.Meta = make(map[string]any)
		}
		for key, fact := range meta {
			existing.Meta[key] = fact
		}
		return
	}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: value.source, To: em.Result.EndpointIdentity(value.owner),
		Kind: basetypes.EdgeValueFlow, SourceNode: value.at, Meta: meta}))
}
