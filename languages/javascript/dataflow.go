package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/jsts"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type jsFieldInfo struct {
	id        string
	fieldType string
	isStatic  bool
}

type jsFieldInfoIndex map[string]jsFieldInfo

type jsFlowScope struct {
	bindings map[string][]string
}

type jsFlowMode uint8

const (
	jsFlowFull jsFlowMode = iota
	jsFlowBase
)

func newJSFlowScope() *jsFlowScope {
	return &jsFlowScope{
		bindings: map[string][]string{},
	}
}

type jsFlowWalker struct {
	ownerID        string
	ownerStartLine int
	ownerReceiver  string
	filePath       string
	src            []byte
	scope          *jsFlowScope
	em             *tsemitter.NodeEmitter
	fieldIndex     jsFieldInfoIndex
	typeIndex      *jsTypeIndex
	emittedLocals  map[string]struct{}
	seenNodes      map[uintptr]struct{}
	mode           jsFlowMode
	facts          *basetypes.FlowFactBuilder
	locations      *jsts.LocationFlow
	controlDepth   int
}

func (h *JSHandler) emitJSDataflow(em *tsemitter.NodeEmitter, src []byte, mode jsFlowMode, facts *basetypes.FlowFactBuilder, candidates map[string]bool, functionBodies *functions.FunctionBodyIndex, ctx *basetypes.HandlerCtx) {
	root := em.Root
	if root == nil {
		return
	}
	filePath := em.FilePath
	funcRangeIndex := basetypes.BuildFuncRangeIndex(em.Result)
	if functionBodies == nil {
		functionBodies = functions.BuildFunctionBodyIndex(root, funcRangeIndex, "function_declaration", "generator_function_declaration", "method_definition", "arrow_function", "generator_function")
	}
	fieldIndex := buildJSFieldInfoIndex(em.Result)
	capturedBindings := jsCapturedBindings(em.Result)
	typeIndex := jsBuildTypeEnv(root, src, em.Result.LexicalIndex)
	if hc, ok := basetypes.GetTyped[jsHandlerContext](ctx, jsCtxKey); ok && hc != nil && hc.typeIndex != nil {
		typeIndex = hc.typeIndex
	}
	for _, ownerID := range functionBodies.Order {
		entry := functionBodies.ByID[ownerID]
		fn := entry.Declaration
		flowOwnerID := jsClosureOwnerID(ctx, ownerID)
		if mode == jsFlowFull && jsFullSelectionActive(ctx, em.Result, candidates) && !candidates[ownerID] && !candidates[flowOwnerID] {
			continue
		}
		body := entry.Body
		if body == nil {
			continue
		}
		receiver := findJSOwnerReceiver(em.Result, ownerID)
		if receiver == "" && flowOwnerID != ownerID {
			receiver = findJSClosureReceiver(em.Result, flowOwnerID)
		}
		walker := &jsFlowWalker{
			ownerID:        flowOwnerID,
			ownerStartLine: entry.StartLine,
			ownerReceiver:  receiver,
			filePath:       filePath,
			src:            src,
			scope:          newJSFlowScope(),
			em:             em,
			fieldIndex:     fieldIndex,
			typeIndex:      typeIndex,
			emittedLocals:  map[string]struct{}{},
			seenNodes:      map[uintptr]struct{}{},
			mode:           mode,
			facts:          facts,
		}
		walker.seedParams(fn)
		for name, binding := range capturedBindings[flowOwnerID] {
			if len(walker.scope.bindings[name]) == 0 {
				walker.scope.bindings[name] = append([]string(nil), binding...)
			}
		}
		walker.walk(body)
		if fn != nil && fn.Type() == operationSyntaxArrowFunction && body.Type() != operationSyntaxStatementBlock {
			walker.handleReturnExpression(body, basetypes.SourceLineFromTreeSitterRow(body.StartPoint().Row))
		}
	}
}

// jsFullSelectionActive keeps an emptied candidate budget from becoming file-wide flow.
func jsFullSelectionActive(ctx *basetypes.HandlerCtx, result *basetypes.ExtractionResult, candidates map[string]bool) bool {
	if len(candidates) > 0 {
		return true
	}
	if ctx != nil && (ctx.FullValueFlowMaxCandidates > 0 || ctx.FullValueFlowMaxComplexity > 0 || ctx.FullValueFlowMaxLoopDepth > 0) {
		return true
	}
	return result != nil && (result.FullValueFlow.CandidateRejectedCount > 0 || result.FullValueFlow.ComplexityRejectedCount > 0)
}

func findJSClosureReceiver(result *basetypes.ExtractionResult, closureID string) string {
	if result == nil {
		return ""
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeMemberOf || edge.From != closureID {
			continue
		}
		for _, node := range result.Nodes {
			if node == nil || node.ID != edge.To || node.Meta == nil {
				continue
			}
			receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
			return receiver
		}
	}
	return ""
}

func (w *jsFlowWalker) seedParams(fn *sitter.Node) {
	pos := 0
	for _, param := range jsCallableParameters(fn) {
		if param == nil {
			continue
		}
		name := jsParameterBindingName(jsParamName(param, w.src))
		if name == "" {
			continue
		}
		line := int(param.StartPoint().Row) + 1
		col := basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column)
		paramID := jsParamNodeID(name, pos, w.filePath, line, col, w.em)
		for _, existing := range w.em.Result.Nodes {
			if existing.Kind == basetypes.KindParam && existing.Name == name && existing.StartLine == line && existing.StartCol == col {
				paramID = existing.ID
				break
			}
		}
		w.ensureParamNode(paramID, name, line, col, basetypes.ParameterIndexFromZeroBased(pos))
		pos++
		w.scope.bindings[strings.TrimPrefix(name, "...")] = []string{paramID}
	}
}

func (w *jsFlowWalker) walk(node *sitter.Node) {
	if node == nil {
		return
	}
	if node.Type() == "arrow_function" || node.Type() == "function_declaration" || node.Type() == "function_expression" || node.Type() == "generator_function" || node.Type() == "generator_function_declaration" || node.Type() == "method_definition" {
		return
	}
	if names := jsFlowLexicalNames(node, w.src); len(names) > 0 {
		w.walkLexicalScope(node, names)
		return
	}
	w.walkContents(node)
}

func (w *jsFlowWalker) walkContents(node *sitter.Node) {
	if jsts.IsConditionalValueFlow(node) {
		w.controlDepth++
		defer func() { w.controlDepth-- }()
	}
	switch node.Type() {
	case "lexical_declaration", "variable_declaration":
		w.handleVariableDeclaration(node)
	case "assignment_expression":
		w.handleAssignment(node)
	case "augmented_assignment_expression":
		w.handleAugmentedAssignment(node)
	case "call_expression":
		w.handleCall(node)
	case "return_statement":
		w.handleReturnStatement(node)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		w.walk(node.NamedChild(i))
	}
}

func buildJSFieldInfoIndex(result *basetypes.ExtractionResult) jsFieldInfoIndex {
	index := make(jsFieldInfoIndex)
	if result != nil && result.FileFactIndex != nil {
		for _, nodes := range result.FileFactIndex.FieldsByReceiver() {
			for _, node := range nodes {
				if node == nil || node.Kind != basetypes.KindField {
					continue
				}
				receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
				if receiver == "" || node.Name == "" {
					continue
				}
				fieldType, _ := node.Meta[basetypes.MetaFieldType].(string)
				isStatic, _ := node.Meta[basetypes.MetaIsStatic].(bool)
				index[receiver+"::"+node.Name] = jsFieldInfo{id: node.ID, fieldType: fieldType, isStatic: isStatic}
			}
		}
		return index
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindField {
			continue
		}
		receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
		if receiver == "" || node.Name == "" {
			continue
		}
		fieldType, _ := node.Meta[basetypes.MetaFieldType].(string)
		isStatic, _ := node.Meta[basetypes.MetaIsStatic].(bool)
		index[receiver+"::"+node.Name] = jsFieldInfo{id: node.ID, fieldType: fieldType, isStatic: isStatic}
	}
	return index
}

func findJSOwnerReceiver(result *basetypes.ExtractionResult, ownerID string) string {
	return result.FileFactIndex.Receiver(ownerID)
}

const (
	jsSemanticQueryGet       = "query_get"
	jsSemanticPathValue      = "path_value"
	jsSemanticHeaderValue    = "header_value"
	jsSemanticBodyValue      = "body_value"
	jsSemanticCookieValue    = "cookie_value"
	jsSemanticRequestBinding = "request_binding"
)

type jsCallSemantics struct {
	category string
	helper   string
}

func classifyJSRequestCall(fn *sitter.Node, src []byte) jsCallSemantics {
	if fn == nil || fn.Type() != "member_expression" {
		return jsCallSemantics{}
	}
	object := fn.ChildByFieldName("object")
	property := fn.ChildByFieldName("property")
	if object == nil || property == nil {
		return jsCallSemantics{}
	}
	objectText := strings.TrimSpace(object.Content(src))
	method := strings.TrimSpace(property.Content(src))
	lower := strings.ToLower(objectText)
	if objectText != "req" && objectText != "request" && !strings.HasPrefix(lower, "req.") && !strings.HasPrefix(lower, "request.") {
		return jsCallSemantics{}
	}
	helper := objectText + "." + method
	switch {
	case strings.Contains(lower, "query") || method == "query" || method == "getQuery":
		return jsCallSemantics{category: jsSemanticQueryGet, helper: helper}
	case strings.Contains(lower, "params") || method == "param" || method == "getParam":
		return jsCallSemantics{category: jsSemanticPathValue, helper: helper}
	case strings.Contains(lower, "header") || method == "getHeader":
		return jsCallSemantics{category: jsSemanticHeaderValue, helper: helper}
	case strings.Contains(lower, "cookie") || method == "getCookie":
		return jsCallSemantics{category: jsSemanticCookieValue, helper: helper}
	case strings.Contains(lower, "body") || method == "json" || method == "body":
		return jsCallSemantics{category: jsSemanticBodyValue, helper: helper}
	default:
		return jsCallSemantics{category: jsSemanticRequestBinding, helper: helper}
	}
}
