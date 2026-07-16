package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitFunction 发射函数节点
func (h *GoHandler) emitFunction(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, paramsByFunc map[string]typeEnv, paramNamesByFunc map[string]map[string]bool, imports map[string]string) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	baseID := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindFunction,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	}.ToNodeID()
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
	node.Meta["signature"] = buildFuncSignature(name, m.Captures["func.params"], m.Captures["func.result"])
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
	em.AddNodeObj(node)
	if v, ok := goFuncSingleReturnLiteral(def.Node, src); ok {
		constValue := &basetypes.ConstValue{NodeID: id, FilePath: em.FilePath, Value: v}
		em.Result.AddConstValue(constValue)
	}
	edge := &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.AddEdgeObj(edge)
	if tparams := goTypeParamNames(def.Node, src); len(tparams) > 0 {
		node.Meta[basetypes.MetaTypeParams] = tparams
	}
	h.emitGoThrowsEdges(node, m.Captures["func.result"], em.FilePath, em)
	h.emitGoFunctionShape(id, def.Node, m.Captures["func.params"], m.Captures["func.result"], src, em, def.StartLine+1, imports)
}

// emitMethod 发射方法节点
func (h *GoHandler) emitMethod(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, paramsByFunc map[string]typeEnv, paramNamesByFunc map[string]map[string]bool, imports map[string]string) {
	name := m.Captures["method.name"].Text
	def := m.Captures["method.def"]
	receiver := captureText(m.Captures["method.receiver"])
	recvName := extractReceiverName(receiver)
	recvType := extractReceiverType(receiver)
	isPtr := receiverIsPtr(receiver)
	// 构建完整接收器类型（含指针符号），仅用于 signature 展示
	recvTypeFull := recvType
	if isPtr {
		recvTypeFull = "*" + recvType
	}
	baseID := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindMethod,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   recvType,
		IsResolved: true,
	}.ToNodeID()
	id, ok := disambiguateID(em.Seen, baseID, def.StartLine+1)
	if !ok {
		return
	}
	var argCount *int
	if pc, ok := m.Captures["method.params"]; ok && pc != nil {
		argCount = langutils.CountNamedChildren(pc.Node)
		if names := extractGoParamNames(pc.Node, src); len(names) > 0 {
			paramNamesByFunc[id] = names
		}
	}
	node := &basetypes.Node{
		ID:        id,
		Kind:      basetypes.KindMethod,
		Name:      name,
		TypeName:  recvType,
		FilePath:  em.FilePath,
		StartLine: def.StartLine + 1,
		EndLine:   def.EndLine + 1,
		Language:  basetypes.LanguageGo,
		ArgCount:  argCount,
		Meta: map[string]any{
			basetypes.MetaReceiver:   recvType,
			basetypes.MetaRecvName:   recvName,
			basetypes.MetaSignature:  buildMethodSignature(recvTypeFull, name, m.Captures["method.params"], m.Captures["method.result"]),
			basetypes.MetaVisibility: VisibilityByCase(name),
			"recv_is_ptr":            isPtr,
		},
	}
	if paramsCap, ok := m.Captures["method.params"]; ok && paramsCap != nil {
		if scope := extractGoParamTypes(paramsCap.Node, src); len(scope) > 0 {
			paramsByFunc[id] = scope
		}
	}
	if recvName != "" {
		paramsByFunc[id] = map[string]string{recvName: recvType}
	}
	if resultCap, ok := m.Captures["method.result"]; ok && resultCap.Text != "" {
		if rt := normalizeGoTypeName(resultCap.Text); rt != "" {
			node.Meta[basetypes.MetaReturnType] = rt
		}
	}
	if doc := ExtractDocAbove(src, def.StartLine, DocLangSlashSlash); doc != "" {
		node.Meta[basetypes.MetaDoc] = doc
	}
	if body := goFuncBody(def.Node); body != nil {
		StampFunctionMetrics(node, body, basetypes.LanguageGo)
	}
	h.scanGoPragmas(src, def.StartLine, node)
	em.AddNodeObj(node)
	// 通过 AST 查找类型定义节点，生成 resolved ownerID 并发射 EdgeMemberOf
	if em.Root != nil && recvType != "" {
		if _, line, col, kind := findGoTypeNodeInAST(em.Root, recvType, src); kind != "" {
			resolvedOwnerID := basetypes.ToNode{
				FilePath:   em.FilePath,
				Name:       recvType,
				NodeKind:   kind,
				StartLine:  line + 1,
				StartCol:   col,
				PkgName:    em.PkgName,
				IsResolved: true,
			}.ToNodeID()
			memberOfEdge := &basetypes.Edge{
				From: id, To: resolvedOwnerID, Kind: basetypes.EdgeMemberOf,
				SourceFile: em.FilePath, Line: def.StartLine + 1,
			}
			em.AddEdgeObj(memberOfEdge)
		}
	}
	if v, ok := goFuncSingleReturnLiteral(def.Node, src); ok {
		constValue := &basetypes.ConstValue{NodeID: id, FilePath: em.FilePath, Value: v}
		em.Result.AddConstValue(constValue)
	}
	edge := &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.AddEdgeObj(edge)
	if tparams := goTypeParamNames(def.Node, src); len(tparams) > 0 {
		node.Meta[basetypes.MetaTypeParams] = tparams
	}
	h.emitGoThrowsEdges(node, m.Captures["method.result"], em.FilePath, em)
	h.emitGoFunctionShape(id, def.Node, m.Captures["method.params"], m.Captures["method.result"],
		src, em, def.StartLine+1, imports)
}

// emitTypeDecl 处理通用的 type X <body> 形式
func (h *GoHandler) emitTypeDecl(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, seen map[string]bool) {
	name := m.Captures["typedef.name"].Text
	if seen[name] {
		return
	}
	seen[name] = true
	def := m.Captures["typedef.def"]
	body := m.Captures["typedef.body"]

	node := &basetypes.Node{
		Name:     name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageGo,
	}
	isStruct := false
	isInterface := false
	if body != nil && body.Node != nil && body.Node.Type() == "interface_type" {
		node.Kind = basetypes.KindInterface
		node.Meta = map[string]any{basetypes.MetaMethods: extractInterfaceMethods(body.Node, src)}
		isInterface = true
	} else {
		node.Kind = basetypes.KindType
		node.Meta = map[string]any{}
		if body != nil && body.Node != nil && body.Node.Type() == "struct_type" {
			isStruct = true
		}
	}
	id := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   node.Kind,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	}.ToNodeID()
	node.ID = id
	if doc := ExtractDocAbove(src, def.StartLine, DocLangSlashSlash); doc != "" {
		node.Meta[basetypes.MetaDoc] = doc
	}
	node.Meta[basetypes.MetaVisibility] = VisibilityByCase(name)
	// type_parameters 字段位于 type_spec 节点上，type_declaration 本身没有该字段
	typeSpecNode := findGoTypeSpec(def.Node)
	if typeSpecNode != nil {
		if tparams := goTypeParamNames(typeSpecNode, src); len(tparams) > 0 {
			node.Meta[basetypes.MetaTypeParams] = tparams
			h.emitGoGenericParamNodes(id, typeSpecNode, src, em, def.StartLine+1)
		}
	}
	em.AddNodeObj(node)
	edgeDefines := &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.AddEdgeObj(edgeDefines)
	if isStruct {
		shape := h.emitGoStructFields(body.Node, src, id, name, em.FileID, em)
		if shape != nil {
			if node.Meta == nil {
				node.Meta = map[string]any{}
			}
			node.Meta[basetypes.MetaShape] = shape
		}
		h.detectGoORMModel(body.Node, src, id, name, em)
	}
	// 接口嵌入边（使用 ToNode）
	if isInterface {
		for _, embed := range extractEmbeddedInterfaceTypes(body.Node, src) {
			toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: embed, Source: basetypes.SourceExt, Language: basetypes.LanguageGo, IsResolved: true}
			edgeComposes := basetypes.MakeEdge(id, toNode, basetypes.EdgeComposes, em.FilePath, def.StartLine+1)
			edgeComposes.Origin = basetypes.OriginASTInferred
			em.AddEdgeObj(edgeComposes)
		}
	}
	// Newtype 继承边（使用 ToNode）
	if !isStruct && body != nil && body.Node != nil {
		if isExtendsNewtypeBody(body.Node.Type()) {
			if target := canonicalizeGoTypeRef(body.Text); target != "" {
				toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, Source: basetypes.SourceExt, Language: basetypes.LanguageGo, IsResolved: true}
				edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeExtends, em.FilePath, def.StartLine+1)
				edge.Origin = basetypes.OriginASTInferred
				em.AddEdgeObj(edge)
			}
		}
	}
}

// emitTypeAlias 处理类型别名 type X = Y
func (h *GoHandler) emitTypeAlias(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, seen map[string]bool) {
	name := m.Captures["alias.name"].Text
	if seen[name] {
		return
	}
	seen[name] = true
	def := m.Captures["alias.def"]
	id := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindType,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	}.ToNodeID()
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindType, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageGo,
		Meta:     map[string]any{basetypes.MetaAlias: true},
	}
	if doc := ExtractDocAbove(src, def.StartLine, DocLangSlashSlash); doc != "" {
		node.Meta[basetypes.MetaDoc] = doc
	}
	node.Meta[basetypes.MetaVisibility] = VisibilityByCase(name)
	if tparams := goTypeParamNames(def.Node, src); len(tparams) > 0 {
		node.Meta[basetypes.MetaTypeParams] = tparams
		h.emitGoGenericParamNodes(id, def.Node, src, em, def.StartLine+1)
	}
	em.AddNodeObj(node)
	edgeDefines := &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.AddEdgeObj(edgeDefines)
	// 类型别名边（使用 ToNode）
	if aliasType, ok := m.Captures["alias.type"]; ok && aliasType != nil {
		if target := canonicalizeGoTypeRef(aliasType.Text); target != "" {
			toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, Source: basetypes.SourceExt, Language: basetypes.LanguageGo, IsResolved: true}
			edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeAliases, em.FilePath, def.StartLine+1)
			edge.Origin = basetypes.OriginASTInferred
			em.AddEdgeObj(edge)
		}
	}
}

// emitVar 发射变量节点
func (h *GoHandler) emitVar(m prequery.QueryResult, em *basetypes.NodeEmitter, tenv typeEnv) {
	nameCap := m.Captures["var.name"]
	def := m.Captures["var.def"]
	if nameCap == nil || nameCap.Text == "" || nameCap.Text == "_" {
		return
	}
	name := nameCap.Text
	id := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindVariable,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	}.ToNodeID()
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindVariable, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageGo,
		Meta:     map[string]any{basetypes.MetaVisibility: VisibilityByCase(name)},
	}
	em.AddNodeObj(node)
	edge := &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.AddEdgeObj(edge)
	if typeCap, ok := m.Captures["var.type"]; ok && typeCap.Text != "" {
		if typeName := normalizeGoTypeName(typeCap.Text); typeName != "" {
			tenv[name] = typeName
		}
	}
}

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
	id := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   kind,
		StartLine:  startLine,
		StartCol:   0,
		PkgName:    em.PkgName,
		IsResolved: true,
	}.ToNodeID()
	meta := map[string]any{basetypes.MetaVisibility: VisibilityByCase(name)}
	node := &basetypes.Node{
		ID: id, Kind: kind, Name: name,
		FilePath: em.FilePath, StartLine: startLine, EndLine: endLine,
		Language: basetypes.LanguageGo,
		Meta:     meta,
	}
	em.AddNodeObj(node)
	edge := &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.AddEdgeObj(edge)
	// 提取常量字面量值（字符串、数值）或别名引用
	if lit, ok := goConstLiteralValue(def.Node, name, src); ok {
		constValue := &basetypes.ConstValue{NodeID: id, FilePath: em.FilePath, Value: lit}
		em.Result.AddConstValue(constValue)
	} else if ref, ok := goConstRefName(def.Node, name, src); ok {
		constValue := &basetypes.ConstValue{NodeID: id, FilePath: em.FilePath, Value: ref}
		em.Result.AddConstValue(constValue)
	}
	// 常量别名链定长点解析：将链式引用解析到最终字面量
	h.resolveConstAliasChain(em.Result)
}

// isExtendsNewtypeBody 判断声明体是否应产生 EdgeExtends 边
func isExtendsNewtypeBody(t string) bool {
	switch t {
	case "type_identifier", "qualified_type", "pointer_type",
		"slice_type", "array_type", "channel_type", "generic_type":
		return true
	}
	return false
}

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
func captureText(c *prequery.CapturedNode) string {
	if c == nil {
		return "()"
	}
	return c.Text
}

// findGoTypeSpec 从 type_declaration 节点中找到 type_spec 子节点
// type_parameters 字段位于 type_spec 上，而不是 type_declaration 上
func findGoTypeSpec(declNode *sitter.Node) *sitter.Node {
	if declNode == nil {
		return nil
	}
	for i := 0; i < int(declNode.NamedChildCount()); i++ {
		c := declNode.NamedChild(i)
		if c != nil && c.Type() == "type_spec" {
			return c
		}
	}
	return nil
}
