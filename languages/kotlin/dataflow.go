package kotlin

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// ktFieldInfo 存储 Kotlin 字段信息（ID 和类型）
type ktFieldInfo struct {
	id        string
	fieldType string
}

// ktFieldIndex 字段索引类型，key 为 "receiver::fieldName"
type ktFieldIndex map[string]ktFieldInfo

// ktFlowScope 数据流作用域，记录变量绑定与类型信息
type ktFlowScope struct {
	bindings map[string][]string
	types    map[string]string
}

// newKtFlowScope 创建新的数据流作用域
func newKtFlowScope() *ktFlowScope {
	return &ktFlowScope{
		bindings: map[string][]string{},
		types:    map[string]string{},
	}
}

// ktFlowWalker Kotlin 数据流遍历器
type ktFlowWalker struct {
	handler        *KtHandler
	ownerID        string
	ownerStartLine int
	ownerReceiver  string
	filePath       string
	src            []byte
	scope          *ktFlowScope
	em             *basetypes.NodeEmitter
	fieldIndex     ktFieldIndex
	emittedLocals  map[string]struct{}
}

// emitKotlinDataflow 为 Kotlin 源代码中的所有函数体生成数据流边
func (h *KtHandler) emitKotlinDataflow(em *basetypes.NodeEmitter, src []byte) {
	filePath := em.FilePath
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(em.Result)
	fieldIndex := h.buildKotlinFieldIndex(em.Result)
	walkKotlinFunctions(root, funcRanges, func(fn *sitter.Node, ownerID string) {
		body := findKotlinFunctionBody(fn)
		if body == nil {
			return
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
		}
		walker.seedKotlinParams(fn)
		walker.walkKotlinBody(body)
	})
}

// walkKotlinFunctions 递归遍历所有 function_declaration 节点
func walkKotlinFunctions(node *sitter.Node, ranges []funcRange, visit func(fn *sitter.Node, ownerID string)) {
	if node == nil {
		return
	}
	if node.Type() == "function_declaration" {
		ownerID := findEnclosingFunc(ranges, int(node.StartPoint().Row)+1)
		if ownerID != "" {
			visit(node, ownerID)
		}
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkKotlinFunctions(node.NamedChild(i), ranges, visit)
	}
}

// seedKotlinParams 从 function_value_parameters 提取参数并注册到作用域
func (w *ktFlowWalker) seedKotlinParams(fn *sitter.Node) {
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
		paramID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: pos, FilePath: w.filePath, StartLine: int(param.StartPoint().Row) + 1, IsResolved: false}, w.em.Context)
		pos++
		w.ensureKotlinParamNode(paramID, name, int(param.StartPoint().Row)+1, int(param.StartPoint().Column))
		w.scope.bindings[name] = []string{paramID}
		if typeName := kotlinParameterTypeName(param, w.src); typeName != "" {
			w.scope.types[name] = typeName
		}
	}
}

// walkKotlinBody 遍历函数体内的 AST 节点，按类型分发处理
func (w *ktFlowWalker) walkKotlinBody(node *sitter.Node) {
	if node == nil {
		return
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

// findKotlinFunctionBody 查找 function_declaration 的 function_body 子节点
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

// findKotlinOwnerReceiver 根据 ownerID 查找所属类型的 receiver 名称
func (h *KtHandler) findKotlinOwnerReceiver(result *basetypes.ExtractionResult, ownerID string) string {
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

// buildKotlinFieldIndex 从结果中构建字段索引（receiver::fieldName → ktFieldInfo）
func (h *KtHandler) buildKotlinFieldIndex(result *basetypes.ExtractionResult) ktFieldIndex {
	index := make(ktFieldIndex)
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

// kotlinParameterName 获取 parameter 节点的参数名称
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

// kotlinParameterTypeName 获取 parameter 节点的参数类型名称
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
