package php

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	tsitter "github.com/winezer0/parser/tsitter"
)

const phpAnonymousFunctionUseClause = "anonymous_function_use_clause"

// recordPhpOpaqueConstructor retains possible configuration in an unknown constructed object.
func (w *phpFlowWalker) recordPhpOpaqueConstructor(expression *tsitter.Node, result string) {
	call := phpUnderlyingCall(expression)
	if w.mode != phpFlowFull || call == nil || call.Type() != phpObjectCreationExpression || result == "" {
		return
	}
	args := phpCreationArguments(call)
	if args == nil {
		return
	}
	seen := make(map[string]bool)
	seenClosures := make(map[string]bool)
	for index := 0; index < int(args.NamedChildCount()); index++ {
		argument := args.NamedChild(index)
		for _, source := range w.exprSources(argument) {
			w.bindPhpConstructorSource(call, source, result, seen)
			for _, closure := range w.phpConstructorCallableAliases(call, source, result) {
				w.bindPhpConstructorClosure(call, closure, result, seen, seenClosures)
			}
		}
		for _, closure := range w.phpNestedCallableSources(argument) {
			w.bindPhpConstructorClosure(call, closure, result, seen, seenClosures)
		}
	}
}

// bindPhpConstructorClosure processes each actual closure at most once per constructed value.
func (w *phpFlowWalker) bindPhpConstructorClosure(call *tsitter.Node, closure, result string, sources, closures map[string]bool) {
	if closures[closure] {
		return
	}
	closures[closure] = true
	w.bindPhpConstructorCaptures(call, closure, result, sources)
}

// bindPhpConstructorCaptures emits only declared capture dependencies with an opaque operation diagnostic.
func (w *phpFlowWalker) bindPhpConstructorCaptures(call *tsitter.Node, closure, result string, seen map[string]bool) {
	for _, capture := range w.em.Result.Edges {
		if capture == nil || capture.Kind != basetypes.EdgeCaptures || capture.From != closure || capture.To == result {
			continue
		}
		name, _ := capture.Meta[basetypes.MetaCapturedVar].(string)
		byReference := phpIsReferenceCapture(w.closureBodies[closure], name, w.src)
		for _, source := range w.phpConstructorCaptureSources(closure, capture.To, byReference) {
			w.bindPhpConstructorSource(call, source, result, seen)
		}
		if byReference {
			w.rememberPhpConstructorReference(call, capture.To, result)
		}
	}
}

type phpDeferredConstructorCapture struct {
	call   *tsitter.Node
	result string
}

// phpIsReferenceCapture recognizes an explicit by-reference use binding without inspecting its body.
func phpIsReferenceCapture(closure *tsitter.Node, name string, source []byte) bool {
	if closure == nil || name == "" {
		return false
	}
	for i := 0; i < int(closure.NamedChildCount()); i++ {
		clause := closure.NamedChild(i)
		if clause.Type() != phpAnonymousFunctionUseClause {
			continue
		}
		for j := 0; j < int(clause.NamedChildCount()); j++ {
			entry := clause.NamedChild(j)
			if entry.Type() == sourceProjectionByRef && strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(entry.Content(source)), "&")) == "$"+name {
				return true
			}
		}
	}
	return false
}

// rememberPhpConstructorReference follows later writes to the same lexical slot conservatively.
func (w *phpFlowWalker) rememberPhpConstructorReference(call *tsitter.Node, declaration, result string) {
	target := w.em.Result.EndpointIdentity(declaration)
	if target.StartLine <= 0 || target.StartCol <= 0 {
		return
	}
	if w.asyncBindings >= w.em.AsyncBindingLimit {
		w.reportPhpConstructorBudget(call, result)
		return
	}
	w.asyncBindings++
	if w.deferredConstructorCaptures == nil {
		w.deferredConstructorCaptures = make(map[string][]phpDeferredConstructorCapture)
	}
	key := fmt.Sprintf("%d:%d", target.StartLine, target.StartCol)
	w.deferredConstructorCaptures[key] = append(w.deferredConstructorCaptures[key], phpDeferredConstructorCapture{call: call, result: result})
}

// phpConstructorCaptureSources preserves a value capture snapshot and follows reference captures dynamically.
func (w *phpFlowWalker) phpConstructorCaptureSources(closure, declaration string, reference bool) []string {
	if !reference {
		if values := w.constructorCaptureSnapshots[closure][declaration]; len(values) > 0 {
			return values
		}
	}
	return w.phpCurrentCaptureSources(declaration)
}

// bindPhpDeferredConstructorCapture retains future values without assuming callback execution order.
func (w *phpFlowWalker) bindPhpDeferredConstructorCapture(key, source string) {
	if w.mode != phpFlowFull {
		return
	}
	for _, capture := range w.deferredConstructorCaptures[key] {
		w.bindPhpConstructorSource(capture.call, source, capture.result, make(map[string]bool))
	}
}

// phpCurrentCaptureSources selects the active values of the captured lexical slot at object construction.
func (w *phpFlowWalker) phpCurrentCaptureSources(declaration string) []string {
	target := w.em.Result.EndpointIdentity(declaration)
	if target.StartLine > 0 && target.StartCol > 0 {
		key := fmt.Sprintf("%d:%d", target.StartLine, target.StartCol)
		if values := w.scope.bindings[key]; len(values) > 0 {
			return values
		}
	}
	return []string{declaration}
}

// bindPhpConstructorSource records an uncertain input-to-object dependency at its actual constructor site.
func (w *phpFlowWalker) bindPhpConstructorSource(call *tsitter.Node, source, result string, seen map[string]bool) {
	if source == "" || source == result || seen[source] {
		return
	}
	seen[source] = true
	line := basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row)
	column := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
	meta := map[string]any{basetypes.MetaCallerCallable: w.ownerID, basetypes.MetaCandidate: true,
		basetypes.MetaValueProof: basetypes.ValueProofCandidate, basetypes.MetaValueAssumption: basetypes.ValueAssumptionOpaqueCall}
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: source, To: w.em.Result.EndpointIdentity(result), Kind: basetypes.EdgeValueFlow,
		SourceFile: w.filePath, Line: line, SourceCol: column, Meta: meta, Origin: basetypes.OriginASTInferred}))
	w.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapOpaqueValueFlow,
		FilePath: w.filePath, Symbol: w.ownerID, NodeID: result, Line: line, Column: column, Count: 1})
}
