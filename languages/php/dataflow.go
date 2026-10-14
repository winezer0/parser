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
	ownerID         string
	ownerStartLine  int
	ownerReceiver   string
	typeEnv         *phpTypeEnv
	filePath        string
	src             []byte
	scope           *phpFlowScope
	em              *tsemitter.NodeEmitter
	emittedLocals   map[string]struct{}
	mode            phpFlowMode
	facts           *basetypes.FlowFactBuilder
	ctx             *basetypes.HandlerCtx
	fieldWriteSites map[phpFieldWriteSite]struct{}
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
	typeEnv := phpTypeEnvForContext(input.ctx, root, input.src)
	funcRangeIndex := basetypes.BuildFuncRangeIndex(input.em.Result)
	if input.functionBodies == nil {
		input.functionBodies = functions.BuildFunctionBodyIndex(root, funcRangeIndex, "function_definition", "method_declaration")
	}
	var fieldWriteSites map[phpFieldWriteSite]struct{}
	if input.mode == phpFlowFull {
		fieldWriteSites = buildPHPFieldWriteSites(input.em.Result)
	}
	for _, ownerID := range input.functionBodies.Order {
		entry := input.functionBodies.ByID[ownerID]
		fn := entry.Declaration
		if input.mode == phpFlowFull && len(input.candidates) > 0 && !input.candidates[ownerID] {
			continue
		}
		body := entry.Body
		if body == nil {
			continue
		}
		receiver := phpCallerReceiverLookup(ownerID, input.em.Result)
		walker := &phpFlowWalker{
			ownerID:         ownerID,
			ownerStartLine:  entry.StartLine,
			ownerReceiver:   receiver,
			typeEnv:         typeEnv,
			filePath:        input.filePath,
			src:             input.src,
			scope:           newPhpFlowScope(),
			em:              input.em,
			emittedLocals:   map[string]struct{}{},
			mode:            input.mode,
			facts:           input.facts,
			ctx:             input.ctx,
			fieldWriteSites: fieldWriteSites,
		}
		walker.seedPhpParams(fn)
		walker.walk(body)
	}
	for _, closureID := range phpOrderedClosureIDs(input.closureBodies) {
		closure := input.closureBodies[closureID]
		if closure == nil || (input.mode == phpFlowFull && len(input.candidates) > 0 && !input.candidates[closureID]) {
			continue
		}
		body := closure.ChildByFieldName("body")
		if body == nil {
			body = closure
		}
		walker := &phpFlowWalker{
			ownerID:         closureID,
			ownerStartLine:  int(closure.StartPoint().Row) + 1,
			ownerReceiver:   phpClosureOwnerReceiver(closureID, input.em.Result),
			typeEnv:         typeEnv,
			filePath:        input.filePath,
			src:             input.src,
			scope:           newPhpFlowScope(),
			em:              input.em,
			emittedLocals:   map[string]struct{}{},
			mode:            input.mode,
			facts:           input.facts,
			ctx:             input.ctx,
			fieldWriteSites: fieldWriteSites,
		}
		walker.seedPhpParams(closure)
		walker.walk(body)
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
		existing := phpIndexedParameter(w.em.Result.FileFactIndex, w.ownerID, declaration)
		if existing == nil {
			reportPHPBindingLookupFailure(w.ctx, w.filePath, declaration.name, declaration.startLine, declaration.startCol, "PHP parameter is missing from the P0 file fact index")
			continue
		}
		w.scope.bindings[declaration.name] = []string{existing.ID}
	}
}

// phpIndexedParameter resolves one P0 parameter by owner, name, and ordinal.
func phpIndexedParameter(index *basetypes.FileFactIndex, ownerID string, declaration phpParameterDeclaration) *basetypes.Node {
	if index == nil {
		return nil
	}
	for _, node := range index.Params(ownerID, declaration.name) {
		if node == nil {
			continue
		}
		position, ok := node.Meta[basetypes.MetaPosition].(int)
		if ok && position == basetypes.ParameterIndexFromZeroBased(declaration.ordinal) {
			return node
		}
	}
	return nil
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

func (w *phpFlowWalker) walk(node *sitter.Node) {
	if node == nil {
		return
	}
	if node.Type() == "anonymous_function" || node.Type() == "arrow_function" || node.Type() == "function_definition" || node.Type() == "method_declaration" {
		return
	}
	switch node.Type() {
	case "assignment_expression":
		w.handlePhpAssignment(node)
	case "function_call_expression", "member_call_expression", "scoped_call_expression":
		w.handlePhpCall(node)
	case "return_statement":
		w.handlePhpReturn(node)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		w.walk(node.NamedChild(i))
	}
}
