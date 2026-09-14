package javascript

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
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
	types    map[string]string
}

type jsFlowMode uint8

const (
	jsFlowFull jsFlowMode = iota
	jsFlowBase
)

func newJSFlowScope() *jsFlowScope {
	return &jsFlowScope{
		bindings: map[string][]string{},
		types:    map[string]string{},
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
	emittedLocals  map[string]struct{}
	seenNodes      map[uintptr]struct{}
	mode           jsFlowMode
	facts          *basetypes.FlowFactBuilder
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
	for _, ownerID := range functionBodies.Order {
		entry := functionBodies.ByID[ownerID]
		fn := entry.Declaration
		if mode == jsFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			continue
		}
		body := entry.Body
		if body == nil {
			continue
		}
		flowOwnerID := jsClosureOwnerID(ctx, ownerID)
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
			emittedLocals:  map[string]struct{}{},
			seenNodes:      map[uintptr]struct{}{},
			mode:           mode,
			facts:          facts,
		}
		walker.seedParams(fn)
		walker.walk(body)
	}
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
	params := fn.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	pos := 0
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param == nil {
			continue
		}
		name := jsParamName(param, w.src)
		if name == "" {
			continue
		}
		paramID := jsParamNodeID(name, pos, w.filePath, int(param.StartPoint().Row)+1, int(param.StartPoint().Column), w.em)
		pos++
		w.ensureParamNode(paramID, name, int(param.StartPoint().Row)+1, int(param.StartPoint().Column))
		w.scope.bindings[name] = []string{paramID}
	}
}

func (w *jsFlowWalker) walk(node *sitter.Node) {
	if node == nil {
		return
	}
	if node.Type() == "arrow_function" || node.Type() == "function_declaration" || node.Type() == "function_expression" || node.Type() == "generator_function" || node.Type() == "generator_function_declaration" || node.Type() == "method_definition" {
		return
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
	case "member_expression", "subscript_expression":
		w.handleMemberRead(node)
	case "return_statement":
		w.handleReturnStatement(node)
	case "update_expression":
		w.handleUpdateExpression(node)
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
	if result != nil && result.FileFactIndex != nil {
		return result.FileFactIndex.Receiver(ownerID)
	}
	for _, node := range result.Nodes {
		if node.ID != ownerID {
			continue
		}
		receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
		return receiver
	}
	return ""
}
