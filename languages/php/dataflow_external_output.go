package php

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

const (
	phpSyntaxEcho           = "echo_statement"
	phpSyntaxPrint          = "print_intrinsic"
	phpSyntaxAnonymousClass = "anonymous_class"
	phpPendingOutputName    = "$php_pending_output"
	phpPendingCallName      = "$php_pending_output_call"
)

// phpHasPossibleOutput locates executable output or calls without entering declarations.
func phpHasPossibleOutput(node *tsitter.Node) bool {
	if node == nil {
		return false
	}
	if node.Type() == phpSyntaxAnonymousClass {
		return phpHasPossibleOutput(phpCreationArguments(node))
	}
	if phpNestedDataflowScope(node) {
		return false
	}
	if node.Type() == phpSyntaxEcho || node.Type() == phpSyntaxPrint {
		return true
	}
	if phpUnderlyingCall(node) != nil {
		return true
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if phpHasPossibleOutput(node.NamedChild(i)) {
			return true
		}
	}
	return false
}

// phpRememberUnknownOutputCall records earlier unresolved invocations without multiplying buffer states.
func (w *phpFlowWalker) phpRememberUnknownOutputCall(call *tsitter.Node) {
	if call == nil || !w.outputCapture && w.outputPorts[w.ownerID] == "" {
		return
	}
	target, ok := w.phpCallTargetNode(call)
	if !ok || target.IsResolved {
		return
	}
	edge := w.em.Edge(tsemitter.EdgeSpec{From: w.ownerID, To: target, Kind: basetypes.EdgeCalls,
		SourceFile: w.filePath, SourceNode: call, Line: basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
		SourceCol: basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)})
	if call.Type() == "scoped_call_expression" {
		name := call.ChildByFieldName("name")
		if name != nil && name.Type() != "name" {
			w.em.Result.AddEdge(edge)
		}
	}
	occurrence, _ := edge.Meta[basetypes.MetaOccurrenceID].(string)
	if occurrence == "" || w.outputPendingSeen[occurrence] {
		return
	}
	if len(w.outputPendingSeen) >= valueflow.DefaultLimits().MaxStates {
		w.reportPhpOutputBudget(call)
		return
	}
	if w.outputPendingSeen == nil {
		w.outputPendingSeen = map[string]bool{}
	}
	w.outputPendingSeen[occurrence] = true
	if w.outputCapture {
		w.outputPendingCalls = append(w.outputPendingCalls, occurrence)
	}
	if w.outputCapture || w.outputPorts[w.ownerID] != "" {
		marker := w.phpPendingOutputNode(call, phpPendingCallName, []string{occurrence})
		if w.outputPorts[w.ownerID] != "" {
			w.phpRecordOutputPort(call, []string{marker})
		}
	}
}

// phpPendingOutputRead leaves a bounded invocation snapshot for cross-file candidate binding.
func (w *phpFlowWalker) phpPendingOutputRead(site *tsitter.Node) string {
	if len(w.outputPendingCalls) == 0 {
		return ""
	}
	return w.phpPendingOutputNode(site, phpPendingOutputName, w.outputPendingCalls)
}

// phpPendingOutputNode preserves call occurrences on a single bounded candidate value.
func (w *phpFlowWalker) phpPendingOutputNode(site *tsitter.Node, name string, occurrences []string) string {
	line := basetypes.SourceLineFromTreeSitterRow(site.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(site.StartPoint().Column)
	meta := map[string]any{basetypes.MetaCallerCallable: w.ownerID,
		basetypes.MetaPossibleOutputCalls: append([]string(nil), occurrences...)}
	if name == phpPendingCallName {
		meta[basetypes.MetaPossibleOutputCallMarker] = true
		meta[basetypes.MetaPossibleOutputForwarder] = w.outputPorts[w.ownerID] != ""
	}
	node := w.em.Node(tsemitter.NodeSpec{Kind: basetypes.KindLocal, Name: name, OwnedByCurrentModule: true,
		QualName: fmt.Sprintf("%s.%s.%d.%d", w.ownerID, name, line, col), StartLine: line, StartCol: col, Meta: meta})
	w.em.Result.AddNode(node)
	return node.ID
}
