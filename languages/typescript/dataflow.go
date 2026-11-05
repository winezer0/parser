package typescript

import (
	"maps"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/languages/langutils/jsts"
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
	tsFlowStructural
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
	locations      *jsts.LocationFlow
	controlDepth   int
	ownerID        string
	ownerTypeID    string
	ownerStartLine int
	ownerReceiver  string
	filePath       string
	src            []byte
	scope          *tsFlowScope
	em             *tsemitter.NodeEmitter
	fieldIndex     tsFieldInfoIndex
	emittedLocals  map[string]struct{}
	mode           tsFlowMode
	facts          *basetypes.FlowFactBuilder
}

func (h *TSHandler) emitTSDataflow(em *tsemitter.NodeEmitter, src []byte, mode tsFlowMode, facts *basetypes.FlowFactBuilder, candidates map[string]bool, functionBodies *functions.FunctionBodyIndex, ctx *basetypes.HandlerCtx) {
	filePath := em.FilePath
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(em.Result)
	if functionBodies == nil {
		functionBodies = functions.BuildFunctionBodyIndex(root, funcRanges, "function_declaration", "generator_function_declaration", "method_definition", "arrow_function", "generator_function", "function_expression")
	}
	memberOwners := tsMemberOwners(em.Result)
	fieldIndex := h.buildTSFieldInfoIndex(em.Result, memberOwners)
	var closureSyntaxIDs map[uint32]string
	if hc, ok := basetypes.GetTyped[tsHandlerContext](ctx, tsCtxKey); ok && hc != nil {
		closureSyntaxIDs = hc.closureSyntaxIDs
	}
	for _, ownerID := range functionBodies.Order {
		entry := functionBodies.ByID[ownerID]
		fn := entry.Declaration
		if fn != nil && (fn.Type() == "arrow_function" || fn.Type() == "function_expression") {
			if closureID := closureSyntaxIDs[fn.StartByte()]; closureID != "" && ownerID != closureID {
				continue
			}
		}
		if mode == tsFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			continue
		}
		body := entry.Body
		if body == nil {
			continue
		}
		flowOwnerID := ownerID
		receiver := findTSOwnerReceiver(em.Result, ownerID)
		if fn != nil && fn.Type() == "arrow_function" {
			receiver = tsArrowLexicalReceiver(fn, src)
		}
		ownerTypeID := memberOwners[flowOwnerID]
		if receiver != "" && fn != nil && fn.Type() == "arrow_function" {
			if exact := tsIndexSignatureOwnerID(fn, receiver, em.Result); exact != "" {
				ownerTypeID = exact
			}
		}
		walker := &tsFlowWalker{
			ownerID:        flowOwnerID,
			ownerTypeID:    ownerTypeID,
			ownerStartLine: entry.StartLine,
			ownerReceiver:  receiver,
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
		walker.seedVisibleBindings(fn)
		walker.walk(body)
		if mode != tsFlowStructural && fn != nil && fn.Type() == "arrow_function" && body.Type() != "statement_block" {
			walker.handleReturnExpression(body, int(body.StartPoint().Row)+1)
		}
	}
}

// emitTSStructuralFieldFacts reuses field identity while selecting bodies by closure readiness.
func (h *TSHandler) emitTSStructuralFieldFacts(src []byte, em *tsemitter.NodeEmitter, ctx *basetypes.HandlerCtx, arrowsOnly bool) {
	bodies := h.tsFunctionBodies(em, ctx)
	selected := &functions.FunctionBodyIndex{ByID: bodies.ByID}
	for _, ownerID := range bodies.Order {
		entry := bodies.ByID[ownerID]
		isArrow := entry.Declaration.Type() == "arrow_function"
		if isArrow != arrowsOnly {
			continue
		}
		selected.Order = append(selected.Order, ownerID)
	}
	h.emitTSDataflow(em, src, tsFlowStructural, nil, nil, selected, ctx)
}

func (w *tsFlowWalker) seedParams(fn *sitter.Node) {
	params := fn.ChildByFieldName("parameters")
	if params == nil && fn.Type() == "arrow_function" {
		params = fn.ChildByFieldName("parameter")
	}
	if params == nil {
		return
	}
	pos := 0
	count := int(params.NamedChildCount())
	if params.Type() == "identifier" {
		count = 1
	}
	for i := 0; i < count; i++ {
		param := params
		if params.Type() != "identifier" {
			param = params.NamedChild(i)
		}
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
		paramID := tsParamNodeID(name, basetypes.ParameterIndexFromZeroBased(pos), w.filePath, int(param.StartPoint().Row)+1, basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column), w.em)
		pos++
		if w.mode != tsFlowStructural {
			w.ensureParamNode(paramID, name, int(param.StartPoint().Row)+1, basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column), pos)
		}
		w.scope.bindings[name] = []string{paramID}
		typeName := normalizeTypeName(tsParamTypeRaw(param, w.src))
		if typeName != "" {
			w.scope.types[name] = typeName
		}
	}
}

// seedVisibleBindings carries outer parameters and preceding local declarations into a nested callable.
func (w *tsFlowWalker) seedVisibleBindings(fn *sitter.Node) {
	if fn == nil {
		return
	}
	for parent := fn.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() == "statement_block" || parent.Type() == "program" {
			w.seedPrecedingLocalTypes(parent, fn.StartByte())
		}
		params := parent.ChildByFieldName("parameters")
		if params == nil {
			continue
		}
		for i := 0; i < int(params.NamedChildCount()); i++ {
			param := params.NamedChild(i)
			name := tsParamName(param, w.src)
			if name == "" || len(w.scope.bindings[name]) != 0 {
				continue
			}
			id := tsParamNodeID(name, basetypes.ParameterIndexFromZeroBased(i), w.filePath, int(param.StartPoint().Row)+1, basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column), w.em)
			w.scope.bindings[name] = []string{id}
			if typeName := normalizeTypeName(tsParamTypeRaw(param, w.src)); typeName != "" {
				w.scope.types[name] = typeName
			}
		}
	}
}

// seedPrecedingLocalTypes keeps the nearest visible declaration for a closure capture.
func (w *tsFlowWalker) seedPrecedingLocalTypes(scope *sitter.Node, before uint32) {
	for i := int(scope.NamedChildCount()) - 1; i >= 0; i-- {
		statement := scope.NamedChild(i)
		if statement == nil || statement.StartByte() >= before || (statement.Type() != "lexical_declaration" && statement.Type() != "variable_declaration") {
			continue
		}
		for j := int(statement.NamedChildCount()) - 1; j >= 0; j-- {
			decl := statement.NamedChild(j)
			if decl == nil || decl.Type() != "variable_declarator" || decl.StartByte() >= before {
				continue
			}
			nameNode := decl.ChildByFieldName("name")
			if nameNode == nil || nameNode.Type() != "identifier" {
				continue
			}
			name := strings.TrimSpace(nameNode.Content(w.src))
			if name == "" || len(w.scope.bindings[name]) != 0 {
				continue
			}
			line := int(nameNode.StartPoint().Row) + 1
			col := basetypes.SourceColumnFromTreeSitterColumn(nameNode.StartPoint().Column)
			w.scope.bindings[name] = []string{tsLocalNodeID(name, line, col, w.filePath, w.em)}
			typeName := normalizeTypeName(tsParamTypeRaw(decl, w.src))
			if typeName == "" {
				typeName = w.constructorTypeName(decl.ChildByFieldName("value"))
			}
			if typeName != "" {
				w.scope.types[name] = typeName
			}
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
		paramID := tsParamNodeID(name, basetypes.ParameterIndexFromZeroBased(*pos), w.filePath, int(node.StartPoint().Row)+1, basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), w.em)
		*pos++
		if w.mode != tsFlowStructural {
			w.ensureParamNode(paramID, name, int(node.StartPoint().Row)+1, basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), *pos)
		}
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
	if node.Type() == "arrow_function" || node.Type() == "function_declaration" || node.Type() == "function_expression" || node.Type() == "generator_function" || node.Type() == "generator_function_declaration" || node.Type() == "method_definition" {
		return
	}
	if node.Type() == "switch_body" {
		w.walkSwitchBody(node)
		return
	}
	if names := tsFlowLexicalNames(node, w.src); len(names) > 0 {
		w.walkLexicalScope(node, names)
		return
	}
	w.walkContents(node)
}

func (w *tsFlowWalker) walkContents(node *sitter.Node) {
	if jsts.IsConditionalValueFlow(node) {
		w.controlDepth++
		defer func() { w.controlDepth-- }()
	}
	if w.mode == tsFlowStructural {
		w.handleStructuralFieldNode(node)
	} else {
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
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		w.walk(node.NamedChild(i))
	}
}

// walkSwitchBody isolates bindings declared in the shared switch lexical scope.
func (w *tsFlowWalker) walkSwitchBody(body *sitter.Node) {
	shadowed := tsSwitchLexicalNames(body, w.src)
	types, bindings := maps.Clone(w.scope.types), maps.Clone(w.scope.bindings)
	for i := 0; i < int(body.NamedChildCount()); i++ {
		for name := range shadowed {
			delete(w.scope.types, name)
			delete(w.scope.bindings, name)
		}
		w.walk(body.NamedChild(i))
	}
	for name := range shadowed {
		delete(w.scope.types, name)
		delete(w.scope.bindings, name)
		if value, ok := types[name]; ok {
			w.scope.types[name] = value
		}
		if value, ok := bindings[name]; ok {
			w.scope.bindings[name] = value
		}
	}
}

// handleStructuralFieldNode tracks local receiver types and emits only field access facts.
func (w *tsFlowWalker) handleStructuralFieldNode(node *sitter.Node) {
	switch node.Type() {
	case "lexical_declaration", "variable_declaration":
		for i := 0; i < int(node.NamedChildCount()); i++ {
			decl := node.NamedChild(i)
			w.recordVariableType(decl)
		}
	case "assignment_expression":
		left := node.ChildByFieldName("left")
		if tsIsMemberLikeAccess(left) {
			w.handleMemberWrite(left)
		} else {
			w.recordAssignmentType(left, node.ChildByFieldName("right"))
		}
	case "augmented_assignment_expression":
		left := node.ChildByFieldName("left")
		if tsIsMemberLikeAccess(left) {
			w.emitMemberRead(left)
			w.emitMemberWrite(left)
		}
	case "update_expression":
		w.handleUpdateExpression(node)
	case "member_expression", "subscript_expression":
		w.handleMemberRead(node)
	}
}

// recordVariableType shares local receiver inference across structural and flow passes.
func (w *tsFlowWalker) recordVariableType(decl *sitter.Node) {
	if decl == nil || decl.Type() != "variable_declarator" {
		return
	}
	name := decl.ChildByFieldName("name")
	if name == nil || name.Type() != "identifier" {
		return
	}
	typeName := normalizeTypeName(tsParamTypeRaw(decl, w.src))
	if typeName == "" {
		typeName = w.resolveExprType(decl.ChildByFieldName("value"))
	}
	if typeName != "" {
		w.scope.types[strings.TrimSpace(name.Content(w.src))] = typeName
	}
}

// recordAssignmentType tracks an inferred identifier receiver after assignment.
func (w *tsFlowWalker) recordAssignmentType(left, right *sitter.Node) {
	if left == nil || left.Type() != "identifier" {
		return
	}
	if typeName := w.resolveExprType(right); typeName != "" {
		w.scope.types[strings.TrimSpace(left.Content(w.src))] = typeName
	}
}
