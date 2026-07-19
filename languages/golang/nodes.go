package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
)

// emitFunction 发射函数节点
func (h *GoHandler) emitFunction(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, paramsByFunc map[string]typeEnv, paramNamesByFunc map[string]map[string]bool, imports map[string]string) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	baseID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindFunction,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	id, ok := disambiguateID(em.Seen, baseID, def.StartLine+1)
	if !ok {
		return
	}
	var argCount *int
	if pc, ok := m.Captures["func.params"]; ok && pc != nil {
		argCount = langutils.CountNamedChildren(pc.Node)
		if names := extractGoParamNames(pc.Node, src); len(names) > 0 {
			paramNamesByFunc[id] = names
		}
	}
	node := &basetypes.Node{
		ID:        id,
		Kind:      basetypes.KindFunction,
		Name:      name,
		FilePath:  em.FilePath,
		StartLine: def.StartLine + 1,
		EndLine:   def.EndLine + 1,
		Language:  basetypes.LanguageGo,
		ArgCount:  argCount,
		Meta:      make(map[string]any),
	}
	node.Meta[basetypes.MetaSignature] = buildFuncSignature(name, m.Captures["func.params"], m.Captures["func.result"])
	if paramsCap, ok := m.Captures["func.params"]; ok && paramsCap != nil {
		if scope := extractGoParamTypes(paramsCap.Node, src); len(scope) > 0 {
			paramsByFunc[id] = scope
		}
	}
	if resultCap, ok := m.Captures["func.result"]; ok && resultCap.Text != "" {
		if rt := normalizeGoTypeName(resultCap.Text); rt != "" {
			node.Meta[basetypes.MetaReturnType] = rt
		}
	}
	if doc := ExtractDocAbove(src, def.StartLine, DocLangSlashSlash); doc != "" {
		node.Meta[basetypes.MetaDoc] = doc
	}
	node.Meta[basetypes.MetaVisibility] = VisibilityByCase(name)
	if body := goFuncBody(def.Node); body != nil {
		StampFunctionMetrics(node, body, basetypes.LanguageGo)
	}
	h.scanGoPragmas(src, def.StartLine, node)
	em.Result.AddNode(em.PrepareNode(node))
	if v, ok := goFuncSingleReturnLiteral(def.Node, src); ok {
		constValue := &basetypes.ConstValue{NodeID: id, FilePath: em.FilePath, Value: v}
		em.Result.AddConstValue(constValue)
	}
	edge := &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.Result.AddEdge(em.PrepareEdge(edge))
	if tparams := goTypeParamNames(def.Node, src); len(tparams) > 0 {
		node.Meta[basetypes.MetaTypeParams] = tparams
	}
	h.emitGoThrowsEdges(node, m.Captures["func.result"], em.FilePath, em)
	h.emitGoFunctionShape(id, def.Node, m.Captures["func.params"], m.Captures["func.result"], src, em, def.StartLine+1, imports)
}

// emitMethod 发射方法节点
// emitMethod 发射方法节点
func (h *GoHandler) emitMethod(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, paramsByFunc map[string]typeEnv, paramNamesByFunc map[string]map[string]bool, imports map[string]string) {
	info, ok := goMethodInfoFromMatch(m, em, src, paramNamesByFunc)
	if !ok {
		return
	}
	node := h.buildGoMethodNode(info, m, src, em)
	recordGoMethodParamTypes(info, m, src, paramsByFunc)
	em.Result.AddNode(em.PrepareNode(node))
	h.emitGoMethodMemberOf(info, em, src)
	if v, ok := goFuncSingleReturnLiteral(info.def.Node, src); ok {
		constValue := &basetypes.ConstValue{NodeID: info.id, FilePath: em.FilePath, Value: v}
		em.Result.AddConstValue(constValue)
	}
	edge := &basetypes.Edge{
		From: em.FileID, To: info.id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: info.def.StartLine + 1,
	}
	em.Result.AddEdge(em.PrepareEdge(edge))
	if tparams := goTypeParamNames(info.def.Node, src); len(tparams) > 0 {
		node.Meta[basetypes.MetaTypeParams] = tparams
	}
	h.emitGoThrowsEdges(node, m.Captures["method.result"], em.FilePath, em)
	h.emitGoFunctionShape(info.id, info.def.Node, m.Captures["method.params"], m.Captures["method.result"],
		src, em, info.def.StartLine+1, imports)
}

// goMethodInfo 保存 Go 方法发射所需的结构化信息
type goMethodInfo struct {
	name         string
	def          *prequery.CapturedNode
	recvName     string
	recvType     string
	recvTypeFull string
	recvIsPtr    bool
	id           string
	argCount     *int
}

// goMethodInfoFromMatch 从查询匹配结果提取 Go 方法基础信息
func goMethodInfoFromMatch(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, paramNamesByFunc map[string]map[string]bool) (goMethodInfo, bool) {
	name := m.Captures["method.name"].Text
	def := m.Captures["method.def"]
	receiver := captureText(m.Captures["method.receiver"])
	recvType := extractReceiverType(receiver)
	info := goMethodInfo{
		name:         name,
		def:          def,
		recvName:     extractReceiverName(receiver),
		recvType:     recvType,
		recvTypeFull: recvType,
		recvIsPtr:    receiverIsPtr(receiver),
	}
	// 构建完整接收器类型（含指针符号），仅用于 signature 展示
	if info.recvIsPtr {
		info.recvTypeFull = "*" + recvType
	}
	baseID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindMethod,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   recvType,
		IsResolved: true,
	}, em.Context)
	id, ok := disambiguateID(em.Seen, baseID, def.StartLine+1)
	if !ok {
		return goMethodInfo{}, false
	}
	info.id = id
	info.argCount = goMethodArgCount(m, src, id, paramNamesByFunc)
	return info, true
}

// goMethodArgCount 提取方法参数数量并记录参数名
func goMethodArgCount(m prequery.QueryResult, src []byte, id string, paramNamesByFunc map[string]map[string]bool) *int {
	pc, ok := m.Captures["method.params"]
	if !ok || pc == nil {
		return nil
	}
	argCount := langutils.CountNamedChildren(pc.Node)
	if names := extractGoParamNames(pc.Node, src); len(names) > 0 {
		paramNamesByFunc[id] = names
	}
	return argCount
}

// buildGoMethodNode 构造 Go 方法节点并补充节点级元数据
func (h *GoHandler) buildGoMethodNode(info goMethodInfo, m prequery.QueryResult, src []byte, em *basetypes.NodeEmitter) *basetypes.Node {
	node := &basetypes.Node{
		ID:        info.id,
		Kind:      basetypes.KindMethod,
		Name:      info.name,
		TypeName:  info.recvType,
		FilePath:  em.FilePath,
		StartLine: info.def.StartLine + 1,
		EndLine:   info.def.EndLine + 1,
		Language:  basetypes.LanguageGo,
		ArgCount:  info.argCount,
		Meta: map[string]any{
			basetypes.MetaReceiver:   info.recvType,
			basetypes.MetaRecvName:   info.recvName,
			basetypes.MetaSignature:  buildMethodSignature(info.recvTypeFull, info.name, m.Captures["method.params"], m.Captures["method.result"]),
			basetypes.MetaVisibility: VisibilityByCase(info.name),
			basetypes.MetaRecvIsPtr:  info.recvIsPtr,
		},
	}
	enrichGoMethodNode(node, info, m, src)
	h.scanGoPragmas(src, info.def.StartLine, node)
	return node
}

// enrichGoMethodNode 补充返回类型、文档和复杂度指标
func enrichGoMethodNode(node *basetypes.Node, info goMethodInfo, m prequery.QueryResult, src []byte) {
	if resultCap, ok := m.Captures["method.result"]; ok && resultCap.Text != "" {
		if rt := normalizeGoTypeName(resultCap.Text); rt != "" {
			node.Meta[basetypes.MetaReturnType] = rt
		}
	}
	if doc := ExtractDocAbove(src, info.def.StartLine, DocLangSlashSlash); doc != "" {
		node.Meta[basetypes.MetaDoc] = doc
	}
	if body := goFuncBody(info.def.Node); body != nil {
		StampFunctionMetrics(node, body, basetypes.LanguageGo)
	}
}

// recordGoMethodParamTypes 记录方法参数类型环境，保持原接收器覆盖行为
func recordGoMethodParamTypes(info goMethodInfo, m prequery.QueryResult, src []byte, paramsByFunc map[string]typeEnv) {
	if paramsCap, ok := m.Captures["method.params"]; ok && paramsCap != nil {
		if scope := extractGoParamTypes(paramsCap.Node, src); len(scope) > 0 {
			paramsByFunc[info.id] = scope
		}
	}
	if info.recvName != "" {
		paramsByFunc[info.id] = map[string]string{info.recvName: info.recvType}
	}
}

// emitGoMethodMemberOf 发射方法到接收器类型的 member_of 边
func (h *GoHandler) emitGoMethodMemberOf(info goMethodInfo, em *basetypes.NodeEmitter, src []byte) {
	// 通过 AST 查找类型定义节点，生成 resolved ownerID 并发射 EdgeMemberOf
	if em.Root == nil || info.recvType == "" {
		return
	}
	if _, line, col, kind := findGoTypeNodeInAST(em.Root, info.recvType, src); kind != "" {
		resolvedOwnerID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       info.recvType,
			NodeKind:   kind,
			StartLine:  line + 1,
			StartCol:   col,
			PkgName:    em.PkgName,
			IsResolved: true,
		}, em.Context)
		memberOfEdge := &basetypes.Edge{
			From: info.id, To: resolvedOwnerID, Kind: basetypes.EdgeMemberOf,
			SourceFile: em.FilePath, Line: info.def.StartLine + 1,
		}
		em.Result.AddEdge(em.PrepareEdge(memberOfEdge))
	}
}

// emitTypeDecl 处理通用的 type X <body> 形式
// emitVar 发射变量节点
func (h *GoHandler) emitVar(m prequery.QueryResult, em *basetypes.NodeEmitter, tenv typeEnv, src []byte) {
	nameCap := m.Captures["var.name"]
	def := m.Captures["var.def"]
	if nameCap == nil || nameCap.Text == "" || nameCap.Text == "_" {
		return
	}
	name := nameCap.Text
	node := &basetypes.Node{
		Kind:     basetypes.KindVariable,
		Name:     name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageGo, PkgName: em.PkgName,
		Meta: map[string]any{basetypes.MetaVisibility: VisibilityByCase(name)},
	}
	em.PrepareNode(node)
	em.Result.AddNode(em.PrepareNode(node))
	edge := &basetypes.Edge{
		From: em.FileID, To: node.ID, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.Result.AddEdge(em.PrepareEdge(edge))
	if valueCap, ok := m.Captures["var.value"]; ok && valueCap.Node != nil {
		if typeName := inferTypeFromGoExpr(valueCap.Node, src); typeName != "" {
			tenv[name] = typeName
			return
		}
	}
	if typeCap, ok := m.Captures["var.type"]; ok && typeCap.Text != "" {
		if typeName := normalizeGoTypeName(typeCap.Text); typeName != "" {
			tenv[name] = typeName
		}
	}
}

// emitConst 发射常量节点
// emitConst 发射常量节点
func (h *GoHandler) emitConst(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	nameCap := m.Captures["const.name"]
	def := m.Captures["const.def"]
	if nameCap == nil || nameCap.Text == "" || nameCap.Text == "_" {
		return
	}
	name := nameCap.Text
	kind := basetypes.KindConstant
	if def != nil && def.Node != nil && containsGoIotaBlock(def.Text) {
		kind = basetypes.KindEnumMember
	}
	// 使用 const_spec 节点的精确行号（替代 const_declaration 块的整体范围）
	startLine, endLine := def.StartLine+1, def.EndLine+1
	if constSpec := nameCap.Node.Parent(); constSpec != nil && constSpec.Type() == "const_spec" {
		startLine = int(constSpec.StartPoint().Row) + 1
		endLine = int(constSpec.EndPoint().Row) + 1
	}
	meta := map[string]any{basetypes.MetaVisibility: VisibilityByCase(name)}
	node := &basetypes.Node{
		Kind:     kind,
		Name:     name,
		FilePath: em.FilePath, StartLine: startLine, EndLine: endLine,
		Language: basetypes.LanguageGo, PkgName: em.PkgName,
		Meta: meta,
	}
	em.PrepareNode(node)
	em.Result.AddNode(em.PrepareNode(node))
	edge := &basetypes.Edge{
		From: em.FileID, To: node.ID, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.Result.AddEdge(em.PrepareEdge(edge))
	// 提取常量字面量值（字符串、数值）或别名引用
	if lit, ok := goConstLiteralValue(def.Node, name, src); ok {
		constValue := &basetypes.ConstValue{NodeID: node.ID, FilePath: em.FilePath, Value: lit}
		em.Result.AddConstValue(constValue)
	} else if ref, ok := goConstRefName(def.Node, name, src); ok {
		constValue := &basetypes.ConstValue{NodeID: node.ID, FilePath: em.FilePath, Value: ref}
		em.Result.AddConstValue(constValue)
	}
	// 常量别名链定长点解析：将链式引用解析到最终字面量
	h.resolveConstAliasChain(em.Result)
}

// isExtendsNewtypeBody 判断声明体是否应产生 EdgeExtends 边
// buildMethodSignature 构造方法签名字符串
func buildMethodSignature(recvType, name string, params, result *prequery.CapturedNode) string {
	sig := "func (" + recvType + ") " + name
	if params != nil {
		sig += "(" + stripNewlines(params.Text) + ")"
	}
	if result != nil {
		sig += " " + stripNewlines(result.Text)
	}
	return sig
}

// captureText 提取捕获节点的文本
// captureText 提取捕获节点的文本
func captureText(c *prequery.CapturedNode) string {
	if c == nil {
		return "()"
	}
	return c.Text
}

// findGoTypeSpec 从 type_declaration 节点中找到 type_spec 子节点
// type_parameters 字段位于 type_spec 上，而不是 type_declaration 上
