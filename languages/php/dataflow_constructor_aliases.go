package php

import (
	"github.com/winezer0/parser/basetypes"
	tsitter "github.com/winezer0/parser/tsitter"
)

// rememberPhpCallableSnapshots retains current lexical values when a closure is assigned.
func (w *phpFlowWalker) rememberPhpCallableSnapshots(expression *tsitter.Node) {
	if w.mode != phpFlowFull {
		return
	}
	for _, closure := range w.phpNestedCallableSources(expression) {
		w.rememberPhpCallableSnapshot(closure)
	}
}

// rememberPhpCallableSnapshot records only captures selected by the existing lexical authority.
func (w *phpFlowWalker) rememberPhpCallableSnapshot(closure string) {
	if w.constructorCaptureSnapshots == nil {
		w.constructorCaptureSnapshots = make(map[string]map[string][]string)
	}
	snapshot := make(map[string][]string)
	for _, edge := range w.em.Result.Edges {
		if edge != nil && edge.Kind == basetypes.EdgeCaptures && edge.From == closure {
			snapshot[edge.To] = append([]string(nil), w.phpCurrentCaptureSources(edge.To)...)
		}
	}
	w.constructorCaptureSnapshots[closure] = snapshot
}

// rememberPhpArrayCallableWrite retains possible closure values written into a known array.
func (w *phpFlowWalker) rememberPhpArrayCallableWrite(left, right *tsitter.Node, object string) {
	if w.mode != phpFlowFull || len(w.constructorCaptureSnapshots) == 0 || left.Type() != operationSyntaxSubscriptExpression || !w.arrayObjects[object] {
		return
	}
	containers := w.selectedSources(left.NamedChild(0))
	sources := dedupePhpStrings(append(w.exprSources(right), w.phpNestedCallableSources(right)...))
	for _, container := range containers {
		seen := make(map[string]bool)
		for _, source := range sources {
			for _, closure := range w.phpConstructorCallableAliases(left, source, container) {
				w.bindPhpConstructorSource(left, closure, container, seen)
			}
		}
	}
}

// phpConstructorCallableAliases follows bounded local value aliases to their actual closure declarations.
func (w *phpFlowWalker) phpConstructorCallableAliases(call *tsitter.Node, source, result string) []string {
	kind := w.em.Result.EndpointIdentity(source).NodeKind
	if kind != basetypes.KindLocal && kind != basetypes.KindClosure {
		return nil
	}
	queue := []string{source}
	seen := map[string]bool{source: true}
	var closures []string
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if w.closureBodies[current] != nil {
			closures = append(closures, current)
			continue
		}
		for _, edge := range w.em.Result.Edges {
			if edge == nil || edge.Kind != basetypes.EdgeValueFlow || edge.To != current || seen[edge.From] {
				continue
			}
			kind := w.em.Result.EdgeSourceIdentity(edge).NodeKind
			if kind != basetypes.KindLocal && kind != basetypes.KindClosure {
				continue
			}
			if len(seen) >= w.em.AsyncBindingLimit {
				w.reportPhpConstructorBudget(call, result)
				return closures
			}
			seen[edge.From] = true
			queue = append(queue, edge.From)
		}
	}
	return closures
}

// reportPhpConstructorBudget exposes bounded alias or deferred-capture incompleteness at the original call.
func (w *phpFlowWalker) reportPhpConstructorBudget(call *tsitter.Node, result string) {
	quality := &w.em.Result.Quality
	quality.Truncated = true
	quality.SetOverallStatus(basetypes.StageStatusPartial)
	quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapValueBindingBudget, FilePath: w.filePath,
		Symbol: w.ownerID, NodeID: result, Line: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
		Column: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), Count: 1})
}
