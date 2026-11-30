package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// assignmentResultCall retains actual return-slot binding for an unbound indexed call result.
func (w *goFlowWalker) assignmentResultCall(expression *sitter.Node) *sitter.Node {
	if expression.Type() == "call_expression" || w.isGenericFunctionCall(expression) {
		return expression
	}
	if expression.Type() == "index_expression" && w.unboundIndexedAccess(expression) {
		return goUnderlyingCallExpression(expression)
	}
	return nil
}

// recordReturnedGoCall shares actual invocation result metadata with local call assignments.
func (w *goFlowWalker) recordReturnedGoCall(call *sitter.Node, position int) {
	target := w.calleeRef(call)
	if !validCalleeTarget(target) {
		return
	}
	callee := w.em.ToNodeID(target)
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: callee, CalleeNode: target,
		CallLine: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row), CallCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), BaseComplete: true}
	result := basetypes.CallResultFact{Source: callee, Target: w.ownerID, Position: position, Meta: goIndexedCandidateMeta(goContainsIndexedAccess(call))}
	if w.mode == goFlowBase && w.facts != nil {
		fact.ResultFacts = []basetypes.CallResultFact{result}
		w.facts.AddCall(fact)
		return
	}
	emitGoReturnsTo(fact, result, w.em)
}

func (w *goFlowWalker) handleCall(n *sitter.Node, lhsLocals []string, statementCall bool, resultCandidates ...[]bool) {
	if n == nil {
		return
	}
	defer w.recordOpaqueEffects(n)
	// A chained call such as exec.Command(...).Output() stores the inner call
	// in the outer selector's function expression. Visit that call explicitly so
	// its argument binding is not lost when only the outer result is assigned.
	if fn := n.ChildByFieldName("function"); fn != nil {
		if nested := goUnderlyingCallExpression(fn); nested != nil && !nested.Equal(n) {
			w.handleCall(nested, nil, true)
		}
	}
	calleeToNode := w.calleeRef(n)
	if !validCalleeTarget(calleeToNode) {
		for _, arg := range w.callArguments(n) {
			w.walk(arg)
		}
		return
	}
	calleeText := w.em.ToNodeID(calleeToNode)
	args := w.callArguments(n)
	receiverValues := w.baseCallReceiverValues(n, calleeToNode)
	w.emitExistingContentArguments(n, calleeToNode, args)
	line := int(n.StartPoint().Row) + 1
	col := basetypes.SourceColumnFromTreeSitterColumn(n.StartPoint().Column)

	// Semantic classification: detecting HTTP handler body related calling patterns
	fn := n.ChildByFieldName("function")
	cs := classifyCall(fn, w.src, w.imports, w.receiverType, w.em.Result.LexicalIndex)
	// Query parameter accessor: extract key names in advance (cs is a value type and requires independent variables)
	queryKey := ""
	if cs.category == semanticFormValue || cs.category == semanticPathValue ||
		cs.category == semanticHeaderValue || cs.category == semanticQueryGet {
		queryKey = firstGoStringLiteralArg(n, w.src)
	}

	if calleeText != "" {
		if w.mode == goFlowFull && w.facts != nil && w.facts.HasBaseCompleteCallAt(w.ownerID, calleeText, line, col) {
			return
		}
		baseComplete := true
		for i, arg := range args {
			if arg == nil {
				continue
			}
			w.walk(arg)
			sources := w.flowSources(arg)
			if w.mode == goFlowBase && len(sources) == 0 && arg.Type() != "identifier" && arg.Type() != "selector_expression" && arg.Type() != "parenthesized_expression" {
				baseComplete = false
			}
			for _, src := range sources {
				if src == "" {
					continue
				}
				if w.mode != goFlowBase {
					w.emitCallArgument(src, goCallArgumentSite{callee: calleeToNode, line: line, col: col, position: i, classification: w.calleeRefClassification(n), semantics: cs, queryKey: queryKey, statementCall: statementCall, candidate: goContainsIndexedAccess(arg) || w.hasAlternativeValues(arg)})
				}
			}
		}
		if w.mode == goFlowBase && w.facts != nil {
			fact := basetypes.CallFact{
				Caller: w.ownerID, Callee: calleeText, CalleeNode: calleeToNode,
				CallClassification: w.calleeRefClassification(n), CallLine: line, CallCol: col, BaseComplete: baseComplete,
				Semantic: basetypes.FlowSemanticFact{Category: cs.category, Helper: cs.helper, QueryKey: queryKey},
			}
			for i, arg := range args {
				if sources := w.simpleExprSources(arg); len(sources) > 0 {
					for _, source := range sources {
						meta := goCallArgumentMeta(cs, queryKey, statementCall)
						if goContainsIndexedAccess(arg) || w.hasAlternativeValues(arg) {
							meta[basetypes.MetaCandidate] = true
						}
						fact.Arguments = append(fact.Arguments, source)
						fact.ArgumentFacts = append(fact.ArgumentFacts, basetypes.CallArgumentFact{
							Source: source, Position: basetypes.ParameterIndexFromZeroBased(i), Meta: meta,
						})
					}
				}
			}
			for i, lhs := range lhsLocals {
				if lhs != "" {
					fact.ResultTargets = append(fact.ResultTargets, lhs)
					candidate := len(resultCandidates) > 0 && i < len(resultCandidates[0]) && resultCandidates[0][i]
					fact.ResultFacts = append(fact.ResultFacts, basetypes.CallResultFact{Target: lhs, Position: i, Meta: goIndexedCandidateMeta(candidate)})
				}
			}
			for index := range fact.ResultFacts {
				if len(receiverValues) > 0 {
					if fact.ResultFacts[index].Meta == nil {
						fact.ResultFacts[index].Meta = make(map[string]any)
					}
					fact.ResultFacts[index].Meta[basetypes.MetaCallReceiverValues] = append([]string(nil), receiverValues...)
				}
			}
			w.facts.AddCall(fact)
		}
	} else {
		for _, arg := range args {
			w.walk(arg)
		}
	}
}
