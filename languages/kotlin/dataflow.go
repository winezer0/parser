package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// ktFieldInfo stores Kotlin field information (ID and type)
type ktFieldInfo struct {
	id        string
	fieldType string
}

// ktFieldIndex field index type, key is "receiver::fieldName"
type ktFieldIndex map[string]ktFieldInfo

// ktFlowScope data flow scope, records variable binding and type information
type ktFlowScope struct {
	bindings map[string][]string
	types    map[string]string
}

type ktFlowMode uint8

const (
	ktFlowFull ktFlowMode = iota
	ktFlowBase
)

// newKtFlowScope creates a new data flow scope
func newKtFlowScope() *ktFlowScope {
	return &ktFlowScope{
		bindings: map[string][]string{},
		types:    map[string]string{},
	}
}

// ktFlowWalker Kotlin data flow walker
type ktFlowWalker struct {
	locations      *tsemitter.LocationValues
	arrayObjects   map[string]bool
	opaqueCalls    map[uintptr]bool
	controlDepth   int
	handler        *KtHandler
	ownerID        string
	ownerStartLine int
	ownerReceiver  string
	filePath       string
	src            []byte
	scope          *ktFlowScope
	em             *tsemitter.NodeEmitter
	fieldIndex     ktFieldIndex
	emittedLocals  map[string]struct{}
	mode           ktFlowMode
	facts          *basetypes.FlowFactBuilder
}

// emitKotlinDataflow generates dataflow edges for all function bodies in Kotlin source code
func (h *KtHandler) emitKotlinDataflow(em *tsemitter.NodeEmitter, src []byte, mode ktFlowMode, facts *basetypes.FlowFactBuilder, candidates map[string]bool, functionBodies *functions.FunctionBodyIndex) {
	filePath := em.FilePath
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(em.Result)
	if functionBodies == nil {
		functionBodies = functions.BuildFunctionBodyIndexWithResolver(root, funcRanges, findKotlinFunctionBody, "function_declaration")
	}
	fieldIndex := h.buildKotlinFieldIndex(em.Result)
	for _, ownerID := range functionBodies.Order {
		entry := functionBodies.ByID[ownerID]
		fn := entry.Declaration
		if mode == ktFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			continue
		}
		body := entry.Body
		if body == nil {
			continue
		}
		walker := &ktFlowWalker{
			handler:        h,
			ownerID:        ownerID,
			ownerStartLine: int(fn.StartPoint().Row) + 1,
			ownerReceiver:  h.findKotlinOwnerReceiver(em.Result, ownerID),
			filePath:       filePath,
			src:            src,
			scope:          newKtFlowScope(),
			em:             em,
			fieldIndex:     fieldIndex,
			emittedLocals:  map[string]struct{}{},
			mode:           mode,
			facts:          facts,
		}
		walker.seedKotlinParams(fn)
		walker.walkKotlinBody(body)
		if fn.Type() == kotlinLambdaLiteral && body.NamedChildCount() > 0 {
			walker.emitKotlinReturnExpression(body.NamedChild(int(body.NamedChildCount() - 1)))
		}
	}
}

// seedKotlinParams extracts parameters from function_value_parameters and registers them in the scope
func (w *ktFlowWalker) seedKotlinParams(fn *sitter.Node) {
	if fn.Type() == kotlinLambdaLiteral && w.em.Result.FileFactIndex != nil {
		for _, parameter := range w.em.Result.FileFactIndex.ParamsForOwner(w.ownerID) {
			w.scope.bindings[parameter.Name] = []string{parameter.ID}
		}
		return
	}
	params := kotlinFindChild(fn, "function_value_parameters")
	if params == nil {
		return
	}
	pos := 0
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param == nil || param.Type() != "parameter" {
			continue
		}
		name := kotlinParameterName(param, w.src)
		if name == "" {
			pos++
			continue
		}
		paramID :=

			w.em.ToNodeID(basetypes.ToNode{
				NodeKind:   basetypes.KindParam,
				Name:       name,
				FilePath:   w.filePath,
				StartLine:  int(param.StartPoint().Row) + 1,
				StartCol:   basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column),
				Language:   basetypes.LanguageKotlin,
				IsResolved: true,
			})

		pos++
		w.ensureKotlinParamNode(paramID, name, int(param.StartPoint().Row)+1, basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column))
		w.scope.bindings[name] = []string{paramID}
		if typeName := kotlinParameterTypeName(param, w.src); typeName != "" {
			w.scope.types[name] = typeName
			if kotlinPossiblyArrayType(typeName) {
				w.kotlinRecordArrayObject(paramID)
			}
		}
	}
}

// walkKotlinBody traverses the AST nodes in the function body and distributes processing by type
func (w *ktFlowWalker) walkKotlinBody(node *sitter.Node) {
	if node == nil {
		return
	}
	if node.Type() == kotlinLambdaLiteral || node.Type() == kotlinAnonymousFunction {
		return
	}
	if kotlinConditionalLocation(node) {
		w.controlDepth++
		defer func() { w.controlDepth-- }()
	}
	switch node.Type() {
	case "property_declaration":
		w.handleKotlinPropertyDeclaration(node)
	case "assignment":
		w.handleKotlinAssignment(node)
	case "call_expression":
		w.handleKotlinCall(node)
	case "navigation_expression":
		w.handleKotlinNavigationExpression(node)
	case "jump_expression":
		w.handleKotlinJumpExpression(node)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		w.walkKotlinBody(node.NamedChild(i))
	}
}

// findKotlinFunctionBody finds the function_body child node of function_declaration
func findKotlinFunctionBody(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child != nil && child.Type() == "function_body" {
			return child
		}
	}
	return nil
}

// findKotlinOwnerReceiver finds the receiver name of the type based on ownerID
func (h *KtHandler) findKotlinOwnerReceiver(result *basetypes.ExtractionResult, ownerID string) string {
	if result != nil && result.FileFactIndex != nil {
		return result.FileFactIndex.Receiver(ownerID)
	}
	for _, node := range result.Nodes {
		if node.ID != ownerID {
			continue
		}
		if r, ok := node.Meta[basetypes.MetaReceiver].(string); ok {
			return r
		}
		return ""
	}
	return ""
}

// buildKotlinFieldIndex Build the field index from the results (receiver::fieldName → ktFieldInfo)
func (h *KtHandler) buildKotlinFieldIndex(result *basetypes.ExtractionResult) ktFieldIndex {
	index := make(ktFieldIndex)
	if result != nil && result.FileFactIndex != nil {
		for _, nodes := range result.FileFactIndex.FieldsByReceiver() {
			for _, node := range nodes {
				if node == nil || node.Kind != basetypes.KindField {
					continue
				}
				receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
				if receiver == "" {
					continue
				}
				fieldType, _ := node.Meta[basetypes.MetaFieldType].(string)
				key := receiver + "::" + node.Name
				if _, ok := index[key]; !ok {
					index[key] = ktFieldInfo{id: node.ID, fieldType: fieldType}
				}
			}
		}
		return index
	}
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindField {
			continue
		}
		receiver, _ := node.Meta[basetypes.MetaReceiver].(string)
		if receiver == "" {
			continue
		}
		fieldType, _ := node.Meta[basetypes.MetaFieldType].(string)
		key := receiver + "::" + node.Name
		info := ktFieldInfo{id: node.ID, fieldType: fieldType}
		if _, ok := index[key]; !ok {
			index[key] = info
		}
	}
	return index
}

// kotlinParameterName gets the parameter name of the parameter node
func kotlinParameterName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && child.Type() == "simple_identifier" {
			return child.Content(src)
		}
	}
	return ""
}

// kotlinParameterTypeName gets the parameter type name of the parameter node
func kotlinParameterTypeName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "user_type", "nullable_type":
			return child.Content(src)
		}
	}
	return ""
}
