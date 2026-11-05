package php

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type phpFlowScope struct {
	bindings map[string][]string
}

type phpFlowMode uint8

const (
	phpFlowFull phpFlowMode = iota
	phpFlowBase
)

func newPhpFlowScope() *phpFlowScope {
	return &phpFlowScope{bindings: map[string][]string{}}
}

type phpFlowWalker struct {
	locations                    *tsemitter.LocationValues
	arrayObjects                 map[string]bool
	opaqueObjects                map[string]bool
	deferredConstructorCaptures  map[string][]phpDeferredConstructorCapture
	constructorCaptureSnapshots  map[string]map[string][]string
	controlDepth                 int
	outputCapture                bool
	outputStorage                string
	outputPorts                  map[string]string
	outputCandidateCalls         map[phpOutputCallSite][]string
	outputBudgetReported         bool
	outputPendingCalls           []string
	outputPendingSeen            map[string]bool
	dynamicBindingEdges          int
	dynamicBindingSeen           map[[2]string]bool
	dynamicBindingBudgetReported bool
	asyncBindings                int
	ownerID                      string
	ownerStartLine               int
	ownerReceiver                string
	closureBodies                map[string]*sitter.Node
	expressions                  *phpExpressionContext
	filePath                     string
	src                          []byte
	scope                        *phpFlowScope
	em                           *tsemitter.NodeEmitter
	mode                         phpFlowMode
	facts                        *basetypes.FlowFactBuilder
	ctx                          *basetypes.HandlerCtx
	fieldWriteSites              map[phpFieldWriteSite]struct{}
	curlHandleAliases            map[string]string
	curlReturnTransfer            map[string]bool
}

type phpFieldWriteSite struct {
	ownerID string
	line    int
	col     int
}

type phpDataflowInput struct {
	filePath       string
	src            []byte
	em             *tsemitter.NodeEmitter
	mode           phpFlowMode
	facts          *basetypes.FlowFactBuilder
	candidates     map[string]bool
	functionBodies *functions.FunctionBodyIndex
	closureBodies  map[string]*sitter.Node
	ctx            *basetypes.HandlerCtx
}

func (h *PhpHandler) emitPhpDataflow(input phpDataflowInput) {
	root := input.em.Root
	if root == nil {
		return
	}
	if input.em.Result.FileFactIndex == nil {
		reportPHPBindingLookupFailure(input.ctx, input.filePath, "", 0, 0, "PHP dataflow requires the P0 file fact index")
		return
	}
	expressions := phpExpressionsForContext(input.ctx, root, input.src)
	if input.functionBodies == nil {
		input.functionBodies = phpExactFunctionBodies(root, input.em.Result)
	}
	var fieldWriteSites map[phpFieldWriteSite]struct{}
	if input.mode == phpFlowFull {
		fieldWriteSites = buildPHPFieldWriteSites(input.em.Result)
	}
	outputPorts, outputCandidateCalls := phpLocalOutputPorts(input, expressions)
	if input.em.FileID != "" {
		fileWalker := &phpFlowWalker{ownerID: input.em.FileID, ownerStartLine: 1,
			closureBodies: input.closureBodies, expressions: expressions, filePath: input.filePath,
			src: input.src, scope: newPhpFlowScope(), em: input.em, mode: input.mode, facts: input.facts,
			ctx: input.ctx, fieldWriteSites: fieldWriteSites, outputPorts: outputPorts, outputCandidateCalls: outputCandidateCalls,
			outputCapture: input.mode == phpFlowFull && phpHasOutputCapture(root, input.src)}
		fileWalker.walk(root)
	}
	for _, ownerID := range input.functionBodies.Order {
		entry := input.functionBodies.ByID[ownerID]
		fn := entry.Declaration
		if input.mode == phpFlowFull && len(input.candidates) > 0 && !input.candidates[ownerID] && outputPorts[ownerID] == "" {
			continue
		}
		body := entry.Body
		if body == nil {
			continue
		}
		receiver := phpCallerReceiverLookup(ownerID, input.em.Result)
		walker := &phpFlowWalker{
			ownerID:              ownerID,
			ownerStartLine:       entry.StartLine,
			ownerReceiver:        receiver,
			closureBodies:        input.closureBodies,
			expressions:          expressions,
			filePath:             input.filePath,
			src:                  input.src,
			scope:                newPhpFlowScope(),
			em:                   input.em,
			mode:                 input.mode,
			facts:                input.facts,
			ctx:                  input.ctx,
			fieldWriteSites:      fieldWriteSites,
			outputCapture:        input.mode == phpFlowFull && phpHasOutputCapture(body, input.src),
			outputPorts:          outputPorts,
			outputCandidateCalls: outputCandidateCalls,
		}
		walker.seedPhpParams(fn)
		walker.walk(body)
	}
	for _, closureID := range phpOrderedClosureIDs(input.closureBodies) {
		closure := input.closureBodies[closureID]
		if closure == nil || (input.mode == phpFlowFull && len(input.candidates) > 0 && !input.candidates[closureID] && outputPorts[closureID] == "") {
			continue
		}
		body := closure.ChildByFieldName("body")
		if body == nil {
			body = closure
		}
		walker := &phpFlowWalker{
			ownerID:              closureID,
			ownerStartLine:       int(closure.StartPoint().Row) + 1,
			ownerReceiver:        phpClosureOwnerReceiver(closureID, input.em.Result),
			closureBodies:        input.closureBodies,
			expressions:          expressions,
			filePath:             input.filePath,
			src:                  input.src,
			scope:                newPhpFlowScope(),
			em:                   input.em,
			mode:                 input.mode,
			facts:                input.facts,
			ctx:                  input.ctx,
			fieldWriteSites:      fieldWriteSites,
			outputCapture:        input.mode == phpFlowFull && phpHasOutputCapture(body, input.src),
			outputPorts:          outputPorts,
			outputCandidateCalls: outputCandidateCalls,
		}
		walker.seedPhpParams(closure)
		walker.walk(body)
		if closure.Type() == operationSyntaxArrowFunction && body != closure {
			walker.handlePhpReturnExpression(body, basetypes.SourceLineFromTreeSitterRow(body.StartPoint().Row))
		}
	}
}

// buildPHPFieldWriteSites indexes structural field writes once for full-flow deduplication.
func buildPHPFieldWriteSites(result *basetypes.ExtractionResult) map[phpFieldWriteSite]struct{} {
	sites := make(map[phpFieldWriteSite]struct{})
	if result == nil {
		return sites
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeWrites || basetypes.ToNodeFromID(edge.To).NodeKind != basetypes.KindField {
			continue
		}
		sites[phpFieldWriteSite{ownerID: edge.From, line: edge.Line, col: edge.SourceCol}] = struct{}{}
	}
	return sites
}

func phpClosureOwnerReceiver(closureID string, result *basetypes.ExtractionResult) string {
	if result == nil {
		return ""
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.From != closureID || edge.Kind != basetypes.EdgeMemberOf {
			continue
		}
		return phpCallerReceiverLookup(edge.To, result)
	}
	return ""
}

func (w *phpFlowWalker) seedPhpParams(fn *sitter.Node) {
	params := fn.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	for _, declaration := range parsePHPParameterDeclarations(params, w.src) {
		var existing *basetypes.Node
		if w.expressions != nil {
			site := findPHPParamName(declaration.node)
			lookup := w.expressions.lookup(site.Content(w.src), "", site)
			id := w.expressions.graphDeclaration(lookup.Binding)
			for _, candidate := range w.em.Result.Nodes {
				if candidate.ID == id && candidate.Kind == basetypes.KindParam {
					existing = candidate
					break
				}
			}
		}
		if existing == nil {
			reportPHPBindingLookupFailure(w.ctx, w.filePath, declaration.name, declaration.startLine, declaration.startCol, "PHP parameter is missing from the P0 file fact index")
			continue
		}
		key, _ := existing.Meta[basetypes.MetaLexicalDeclaration].(string)
		if key != "" {
			w.scope.bindings[key] = []string{existing.ID}
		}
	}
}

func reportPHPBindingLookupFailure(ctx *basetypes.HandlerCtx, filePath, symbol string, line, col int, message string) {
	if ctx == nil {
		return
	}
	ctx.ReportStageDiagnostic(basetypes.StageDiagnostic{
		Code: basetypes.DiagnosticBindingLookupFailed, Message: message,
		FilePath: filePath, Symbol: symbol, Line: line, Column: col,
	})
}

func phpCallerReceiverLookup(callerID string, result *basetypes.ExtractionResult) string {
	if result == nil || result.FileFactIndex == nil {
		return ""
	}
	return result.FileFactIndex.Receiver(callerID)
}

// phpNestedDataflowScope separates callable and type declarations from their enclosing execution.
func phpNestedDataflowScope(node *sitter.Node) bool {
	if node == nil || phpIsTypeScope(node) {
		return true
	}
	switch node.Type() {
	case "class_declaration", "interface_declaration", "trait_declaration", "enum_declaration", phpSyntaxAnonymousClass:
		return true
	}
	return false
}

func (w *phpFlowWalker) walk(node *sitter.Node) {
	if node == nil {
		return
	}
	if node.Type() == phpSyntaxAnonymousClass {
		w.walk(phpCreationArguments(node))
		return
	}
	if phpNestedDataflowScope(node) {
		return
	}
	if phpConditionalLocation(node) {
		w.controlDepth++
		defer func() { w.controlDepth-- }()
	}
	if w.mode == phpFlowFull && phpLoopLocation(node) {
		values := w.locationValues()
		values.EnterLoop()
		defer values.LeaveLoop()
	}
	switch node.Type() {
	case "assignment_expression":
		w.handlePhpAssignment(node)
	case "function_call_expression", "member_call_expression", "nullsafe_member_call_expression", "scoped_call_expression", phpObjectCreationExpression:
		w.handlePhpCall(node)
	case "return_statement":
		w.handlePhpReturn(node)
	case phpYieldExpression:
		w.handlePhpYield(node)
	case phpSyntaxEcho, phpSyntaxPrint:
		w.recordPhpPossibleOutput(node, w.exprSources(node))
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		w.walk(node.NamedChild(i))
	}
}
