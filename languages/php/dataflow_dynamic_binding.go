package php

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

const (
	phpDynamicBindingKey = "dynamic:"
	phpDynamicReadName   = "$php_dynamic_binding_read"
	phpDynamicResultName = "$php_dynamic_binding_result"
)

// phpDynamicBinding returns only a syntactically present candidate in an unknown dynamic scope.
func (w *phpFlowWalker) phpDynamicBinding(site *tsitter.Node, write bool) (string, string) {
	if w.mode != phpFlowFull || site == nil || w.expressions == nil {
		return "", ""
	}
	lookup := w.bindingAt(site, write)
	if !lookup.Dynamic || lookup.State != basetypes.LexicalUnknown {
		return "", ""
	}
	w.phpDynamicBindingGap(site, "")
	if lookup.Binding.Declaration.Line == 0 {
		return "", ""
	}
	decl := w.expressions.graphDeclaration(lookup.Binding)
	if decl == "" {
		return "", ""
	}
	key := fmt.Sprintf("%s%d:%d", phpDynamicBindingKey, lookup.Binding.Declaration.Line, lookup.Binding.Declaration.Column)
	return key, decl
}

// phpDynamicNode creates a per-occurrence value without asserting a variable identity.
func (w *phpFlowWalker) phpDynamicNode(site *tsitter.Node, name string) string {
	line := basetypes.SourceLineFromTreeSitterRow(site.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(site.StartPoint().Column)
	node := w.em.Node(tsemitter.NodeSpec{Kind: basetypes.KindLocal, Name: name, OwnedByCurrentModule: true,
		QualName: fmt.Sprintf("%s.%s.%d.%d", w.ownerID, name, line, col), StartLine: line, StartCol: col,
		Meta: map[string]any{basetypes.MetaCallerCallable: w.ownerID}})
	w.em.Result.AddNode(node)
	return node.ID
}

// phpDynamicEdge records the possible binding and a located completeness gap.
func (w *phpFlowWalker) phpDynamicEdge(site *tsitter.Node, from, to string) {
	if from == "" || to == "" || from == to {
		return
	}
	key := [2]string{from, to}
	if w.dynamicBindingSeen[key] {
		return
	}
	if w.dynamicBindingEdges >= valueflow.DefaultLimits().MaxStates {
		w.phpDynamicBindingBudget(site)
		return
	}
	w.dynamicBindingEdges++
	if w.dynamicBindingSeen == nil {
		w.dynamicBindingSeen = map[[2]string]bool{}
	}
	w.dynamicBindingSeen[key] = true
	meta := map[string]any{basetypes.MetaCallerCallable: w.ownerID, basetypes.MetaCandidate: true,
		basetypes.MetaValueProof: basetypes.ValueProofCandidate, basetypes.MetaValueAssumption: basetypes.ValueAssumptionOpaqueBinding}
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: from, To: w.em.Result.EndpointIdentity(to), Kind: basetypes.EdgeValueFlow,
		SourceFile: w.filePath, SourceNode: site, Origin: basetypes.OriginASTInferred, Meta: meta}))
	w.phpDynamicBindingGap(site, to)
}

// phpDynamicBindingGap preserves the location of an unresolved variable binding.
func (w *phpFlowWalker) phpDynamicBindingGap(site *tsitter.Node, nodeID string) {
	w.em.Result.Quality.SetOverallStatus(basetypes.StageStatusPartial)
	w.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapOpaqueValueFlow, FilePath: w.filePath,
		Symbol: w.ownerID, NodeID: nodeID, Line: basetypes.SourceLineFromTreeSitterRow(site.StartPoint().Row),
		Column: basetypes.SourceColumnFromTreeSitterColumn(site.StartPoint().Column), Count: 1})
}

// phpDynamicBindingBudget reports incomplete candidate propagation at the first rejected site.
func (w *phpFlowWalker) phpDynamicBindingBudget(site *tsitter.Node) {
	if w.dynamicBindingBudgetReported {
		return
	}
	w.dynamicBindingBudgetReported = true
	w.em.Result.Quality.Truncated = true
	w.em.Result.Quality.SetOverallStatus(basetypes.StageStatusPartial)
	w.em.Result.Quality.AddDiagnostic(basetypes.StageDiagnostic{Code: basetypes.GapValueBindingBudget, FilePath: w.filePath,
		Symbol: w.ownerID, Line: basetypes.SourceLineFromTreeSitterRow(site.StartPoint().Row),
		Column: basetypes.SourceColumnFromTreeSitterColumn(site.StartPoint().Column), Count: 1})
}

// phpDynamicRead projects available values through an explicitly uncertain read.
func (w *phpFlowWalker) phpDynamicRead(site *tsitter.Node) []string {
	key, decl := w.phpDynamicBinding(site, false)
	if key == "" {
		return nil
	}
	sources := w.scope.bindings[key]
	if len(sources) == 0 {
		sources = []string{decl}
	}
	value := w.phpDynamicNode(site, phpDynamicReadName)
	for _, source := range dedupePhpStrings(sources) {
		w.phpDynamicEdge(site, source, value)
	}
	return []string{value}
}

// phpDynamicSimpleSources keeps dynamic candidates when the base stage owns a simple expression.
func (w *phpFlowWalker) phpDynamicSimpleSources(node *tsitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case sourceProjectionVariableName:
		return w.phpDynamicRead(node)
	case operationSyntaxParenthesizedValue:
		if node.NamedChildCount() > 0 {
			return w.phpDynamicSimpleSources(node.NamedChild(0))
		}
	}
	return nil
}

// phpDynamicAssignment retains possible writes without treating a dynamic scope as resolved.
func (w *phpFlowWalker) phpDynamicAssignment(left, right *tsitter.Node) {
	key, decl := w.phpDynamicBinding(left, true)
	if key == "" {
		return
	}
	if len(w.scope.bindings[key]) >= valueflow.DefaultLimits().MaxStates {
		w.phpDynamicBindingBudget(left)
		return
	}
	target := decl
	if len(w.scope.bindings[key]) > 0 {
		name := strings.TrimPrefix(strings.TrimSpace(left.Content(w.src)), "$")
		target = w.phpWriteVersion(left, name)
	}
	if call := phpUnderlyingCall(right); call != nil {
		result := w.phpDynamicNode(left, phpDynamicResultName)
		w.handlePhpReturnsToExpr(call, result)
		w.bindPhpCapturedOutput(call, result)
		w.phpDynamicEdge(left, result, target)
	} else {
		for _, source := range w.exprSources(right) {
			w.phpDynamicEdge(left, source, target)
		}
	}
	w.scope.bindings[key] = dedupePhpStrings(append(w.scope.bindings[key], target))
}
