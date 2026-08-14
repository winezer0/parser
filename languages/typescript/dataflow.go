package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type tsFieldInfo struct {
	id        string
	fieldType string
	isStatic  bool
}

type tsFieldInfoIndex map[string]tsFieldInfo

type tsFlowMode uint8

const (
	tsFlowFull tsFlowMode = iota
	tsFlowBase
)

type tsFlowScope struct {
	bindings map[string][]string
	types    map[string]string
}

func newTSFlowScope() *tsFlowScope {
	return &tsFlowScope{
		bindings: map[string][]string{},
		types:    map[string]string{},
	}
}

type tsFlowWalker struct {
	ownerID        string
	ownerStartLine int
	ownerReceiver  string
	filePath       string
	src            []byte
	scope          *tsFlowScope
	em             *tsemitter.NodeEmitter
	fieldIndex     tsFieldInfoIndex
	emittedLocals  map[string]struct{}
	mode           tsFlowMode
	facts          *basetypes.FlowFactCache
}

func (h *TSHandler) emitTSDataflow(em *tsemitter.NodeEmitter, src []byte, mode tsFlowMode, facts *basetypes.FlowFactCache, candidates map[string]bool, functionBodies *langutils.FunctionBodyIndex) {
	filePath := em.FilePath
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(em.Result)
	if functionBodies == nil {
		functionBodies = langutils.BuildFunctionBodyIndex(root, funcRanges, "function_declaration", "generator_function_declaration", "method_definition", "arrow_function", "generator_function", "function_expression")
	}
	fieldIndex := h.buildTSFieldInfoIndex(em.Result)
	for _, ownerID := range functionBodies.Order {
		entry := functionBodies.ByID[ownerID]
		fn := entry.Declaration
		if mode == tsFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			continue
		}
		body := entry.Body
		if body == nil {
			continue
		}
		walker := &tsFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: entry.StartLine,
			ownerReceiver:  findTSOwnerReceiver(em.Result, ownerID),
			filePath:       filePath,
			src:            src,
			scope:          newTSFlowScope(),
			em:             em,
			fieldIndex:     fieldIndex,
			emittedLocals:  map[string]struct{}{},
			mode:           mode,
			facts:          facts,
		}
		walker.seedParams(fn)
		walker.walk(body)
	}
}

func (w *tsFlowWalker) seedParams(fn *sitter.Node) {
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
		if tsIsPatternNode(param) {
			w.seedDestructuredParam(param, &pos)
			continue
		}
		pattern := param.ChildByFieldName("pattern")
		if pattern != nil && tsIsPatternNode(pattern) {
			w.seedDestructuredParam(pattern, &pos)
			continue
		}
		name := tsParamName(param, w.src)
		if name == "" {
			continue
		}
		paramID := tsParamNodeID(name, pos, w.filePath, int(param.StartPoint().Row)+1, w.em.Context)
		pos++
		w.ensureParamNode(paramID, name, int(param.StartPoint().Row)+1, int(param.StartPoint().Column))
		w.scope.bindings[name] = []string{paramID}
		typeName := tsParamTypeName(param, w.src)
		if typeName != "" {
			w.scope.types[name] = typeName
		}
	}
}

func (w *tsFlowWalker) seedDestructuredParam(node *sitter.Node, pos *int) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "identifier", "shorthand_property_identifier_pattern":
		name := strings.TrimSpace(node.Content(w.src))
		if name == "" {
			return
		}
		paramID := tsParamNodeID(name, *pos, w.filePath, int(node.StartPoint().Row)+1, w.em.Context)
		*pos++
		w.ensureParamNode(paramID, name, int(node.StartPoint().Row)+1, int(node.StartPoint().Column))
		w.scope.bindings[name] = []string{paramID}
	case "array_pattern", "object_pattern":
		for i := 0; i < int(node.NamedChildCount()); i++ {
			w.seedDestructuredParam(node.NamedChild(i), pos)
		}
	case "pair_pattern":
		w.seedDestructuredParam(node.ChildByFieldName("value"), pos)
	case "object_assignment_pattern", "assignment_pattern":
		w.seedDestructuredParam(node.ChildByFieldName("left"), pos)
	}
}

func (w *tsFlowWalker) walk(node *sitter.Node) {
	if node == nil {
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
