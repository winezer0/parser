package rust

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitFunction 发射 Rust 顶层函数节点
func (h *RustHandler) emitFunction(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	// 跳过 impl 块内部的方法定义（由 emitImpl 作为 KindMethod 发射，避免重复）
	if def.Node != nil && isInsideImpl(def.Node) {
		return
	}
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{}
	h.stampRustFunctionShape(def.Node, src, meta)
	nodeAuto25 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: rustArgCount(def.Node)})
	em.Result.AddNode(nodeAuto25)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto25.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto25.ID
	h.emitRustFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
	if tp := m.Captures["func.type_params"]; tp != nil {
		langutils.EmitGenericParams(id, tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
}

func (h *RustHandler) emitStruct(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["struct.name"].Text
	def := m.Captures["struct.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	meta := map[string]any{basetypes.MetaKind: "struct"}
	if paramsCap := m.Captures["struct.type_params"]; paramsCap != nil && paramsCap.Node != nil {
		var genericNames []string
		for i := 0; i < int(paramsCap.Node.NamedChildCount()); i++ {
			child := paramsCap.Node.NamedChild(i)
			if child == nil || child.Type() != "type_parameter" {
				continue
			}
			nameNode := child.ChildByFieldName("name")
			if nameNode != nil {
				if gName := strings.TrimSpace(nameNode.Content(src)); gName != "" {
					genericNames = append(genericNames, gName)
				}
			}
		}
		if len(genericNames) > 0 {
			meta[basetypes.MetaParams] = genericNames
		}
	}
	nodeAuto57 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto57)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto57.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	structID := nodeAuto57.ID
	// Emit generic param nodes
	if tp := m.Captures["struct.type_params"]; tp != nil {
		langutils.EmitGenericParams(structID, tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
}

func (h *RustHandler) emitEnum(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["enum.name"].Text
	def := m.Captures["enum.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	nodeAuto70 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: map[string]any{basetypes.MetaKind: "enum"}, ArgCount: nil})
	em.Result.AddNode(nodeAuto70)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto70.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
}

func (h *RustHandler) emitTrait(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["trait.name"].Text
	def := m.Captures["trait.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	nodeAuto79 := em.Node(basetypes.NodeSpec{Kind: basetypes.KindInterface, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto79)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto79.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	traitID := nodeAuto79.ID
	if tp := m.Captures["trait.type_params"]; tp != nil {
		langutils.EmitGenericParams(traitID, tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
	if def.Node == nil {
		return
	}
	body := def.Node.ChildByFieldName("body")
	if body == nil {
		return
	}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		child := body.NamedChild(i)
		if child == nil || child.Type() != "function_signature_item" {
			continue
		}
		nameNode := child.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		methodName := strings.TrimSpace(nameNode.Content(src))
		if methodName == "" {
			continue
		}
		ac := rustArgCount(child)
		methodID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       methodName,
			NodeKind:   basetypes.KindMethod,
			StartLine:  int(child.StartPoint().Row) + 1,
			StartCol:   int(child.StartPoint().Column),
			PkgName:    em.PkgName,
			TypeName:   name,
			ArgCount:   ac,
			IsResolved: true,
		}, em.Context)
		if !em.TryAddID(methodID) {
			continue
		}
		meta := map[string]any{basetypes.MetaReceiver: name, basetypes.MetaImplTrait: name}
		h.stampRustFunctionShape(child, src, meta)
		em.Result.AddNode(em.Node(basetypes.NodeSpec{Kind: basetypes.KindMethod, Name: methodName, StartLine: int(child.StartPoint().Row) + 1, StartCol: int(child.StartPoint().Column), EndLine: int(child.EndPoint().Row) + 1, EndCol: int(child.EndPoint().Column), TypeName: name, Meta: meta, ArgCount: ac}))
		em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: methodID, To: basetypes.ToNode{ID: traitID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: int(child.StartPoint().Row) + 1}))
		h.emitRustFunctionShapeSubGraph(methodID, child, src, em.FilePath, int(child.StartPoint().Row)+1, em.Result)
	}
}

func (h *RustHandler) emitImpl(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	root := em.Root
	def := m.Captures["impl.def"]
	if def == nil || def.Node == nil {
		return
	}
	typeName := normalizeRustTypeName(m.Captures["impl.type"].Text)
	if typeName == "" {
		return
	}
	// 联合查找类型节点（优先已发射节点，回退 AST 查找或未解析目标）
	owner := findRustTypeOwnerID(em, root, typeName, src)
	ownerID := owner.ID
	traitCap := m.Captures["impl.trait"]
	traitName := ""
	if traitCap != nil {
		traitName = normalizeRustTypeName(traitCap.Text)
	}
	if traitName != "" && ownerID != "" {
		em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: ownerID, To: basetypes.ToNode{Name: traitName, Language: basetypes.LanguageRust, NodeKind: basetypes.KindInterface, IsResolved: false}, Kind: basetypes.EdgeImplements, Line: def.StartLine + 1}))
	}
	implBody := def.Node.ChildByFieldName("body")
	if implBody == nil {
		implBody = rustFindImplBody(def.Node)
	}
	if implBody == nil {
		return
	}
	for index := 0; index < int(implBody.NamedChildCount()); index++ {
		child := implBody.NamedChild(index)
		if child == nil || child.Type() != "function_item" {
			continue
		}
		nameNode := child.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		name := strings.TrimSpace(nameNode.Content(src))
		if name == "" {
			continue
		}
		ac := rustArgCount(child)
		methodID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindMethod,
			StartLine:  int(child.StartPoint().Row) + 1,
			StartCol:   int(child.StartPoint().Column),
			PkgName:    em.PkgName,
			TypeName:   typeName,
			ArgCount:   ac,
			IsResolved: true,
		}, em.Context)
		if !em.TryAddID(methodID) {
			continue
		}
		meta := map[string]any{basetypes.MetaReceiver: typeName}
		if traitName != "" {
			meta[basetypes.MetaImplTrait] = traitName
		}
		h.stampRustFunctionShape(child, src, meta)
		em.Result.AddNode(em.Node(basetypes.NodeSpec{Kind: basetypes.KindMethod, Name: name, StartLine: int(child.StartPoint().Row) + 1, StartCol: int(child.StartPoint().Column), EndLine: int(child.EndPoint().Row) + 1, EndCol: int(child.EndPoint().Column), TypeName: typeName, Meta: meta, ArgCount: ac}))
		if ownerID != "" {
			em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: methodID, To: basetypes.ToNode{ID: ownerID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: int(child.StartPoint().Row) + 1}))
		}
		h.emitRustFunctionShapeSubGraph(methodID, child, src, em.FilePath, int(child.StartPoint().Row)+1, em.Result)
	}
}

func (h *RustHandler) emitVariant(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["variant.name"].Text
	def := m.Captures["variant.def"]
	if def == nil || def.Node == nil || name == "" {
		return
	}
	enumNode := def.Node.Parent()
	for enumNode != nil && enumNode.Type() != "enum_item" {
		enumNode = enumNode.Parent()
	}
	if enumNode == nil {
		return
	}
	enumNameNode := enumNode.ChildByFieldName("name")
	if enumNameNode == nil {
		return
	}
	enumName := strings.TrimSpace(enumNameNode.Content(src))
	if enumName == "" {
		return
	}
	variantID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindEnumMember,
		StartLine:  def.StartLine + 1,
		StartCol:   def.StartCol,
		PkgName:    em.PkgName,
		TypeName:   enumName,
		IsResolved: true,
	}, em.Context)
	enumID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       enumName,
		NodeKind:   basetypes.KindType,
		StartLine:  int(enumNode.StartPoint().Row) + 1,
		StartCol:   int(enumNode.StartPoint().Column),
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	em.Result.AddNode(em.Node(basetypes.NodeSpec{Kind: basetypes.KindEnumMember, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: enumName, Meta: map[string]any{basetypes.MetaReceiver: enumName}, ArgCount: nil}))
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: variantID, To: basetypes.ToNode{ID: enumID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1}))
}

func (h *RustHandler) emitField(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["field.name"].Text
	def := m.Captures["field.def"]
	if def == nil || def.Node == nil || name == "" {
		return
	}
	structNode := def.Node.Parent()
	for structNode != nil && structNode.Type() != "struct_item" {
		structNode = structNode.Parent()
	}
	if structNode == nil {
		return
	}
	structNameNode := structNode.ChildByFieldName("name")
	if structNameNode == nil {
		return
	}
	structName := strings.TrimSpace(structNameNode.Content(src))
	if structName == "" {
		return
	}
	fieldID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindField,
		StartLine:  def.StartLine + 1,
		StartCol:   def.StartCol,
		PkgName:    em.PkgName,
		TypeName:   structName,
		IsResolved: true,
	}, em.Context)
	structID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       structName,
		NodeKind:   basetypes.KindType,
		StartLine:  int(structNode.StartPoint().Row) + 1,
		StartCol:   int(structNode.StartPoint().Column),
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	meta := map[string]any{basetypes.MetaReceiver: structName}
	if typeNode := def.Node.ChildByFieldName("type"); typeNode != nil {
		if typeName := normalizeRustTypeName(typeNode.Content(src)); typeName != "" {
			meta[basetypes.MetaFieldType] = typeName
		}
	}
	em.Result.AddNode(em.Node(basetypes.NodeSpec{Kind: basetypes.KindField, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: structName, Meta: meta, ArgCount: nil}))
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: fieldID, To: basetypes.ToNode{ID: structID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1}))
}

func (h *RustHandler) emitNamed(m prequery.QueryResult, kind string, em *basetypes.NodeEmitter, src []byte) {
	var name string
	var def *prequery.CapturedNode
	if kind == "const" {
		name = m.Captures["const.name"].Text
		def = m.Captures["const.def"]
	} else {
		name = m.Captures["static.name"].Text
		def = m.Captures["static.def"]
	}
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	nodeKind := basetypes.KindConstant
	if kind == "static" {
		nodeKind = basetypes.KindVariable
	}
	nodeAuto306 := em.Node(basetypes.NodeSpec{Kind: nodeKind, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: nil, ArgCount: nil})
	em.Result.AddNode(nodeAuto306)
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto306.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	id := nodeAuto306.ID
	// 持久化常量值到 ConstValues
	if nodeKind == basetypes.KindConstant {
		if v, ok := rustConstLiteralValue(def.Node, src); ok {
			constValue := &basetypes.ConstValue{NodeID: id, FilePath: em.FilePath, Value: v}
			em.Result.AddConstValue(constValue)
		}
	}
}

// isInsideImpl 检查 function_item 节点是否在 impl_item 内部
// 仅对直接的 impl 方法返回 true；嵌套函数（方法内定义的函数）返回 false
func isInsideImpl(node *sitter.Node) bool {
	for p := node.Parent(); p != nil; p = p.Parent() {
		switch p.Type() {
		case "impl_item":
			return true
		case "function_item", "closure_expression":
			return false
		case "source_file", "mod_item":
			return false
		}
	}
	return false
}

// rustConstLiteralValue 从 Rust const_item 中提取字符串或数字字面量值
func rustConstLiteralValue(constItem *sitter.Node, src []byte) (string, bool) {
	if constItem == nil {
		return "", false
	}
	if val := constItem.ChildByFieldName("value"); val != nil {
		switch val.Type() {
		case "string_literal":
			return val.Content(src), true
		case "integer_literal":
			return val.Content(src), true
		case "float_literal":
			return val.Content(src), true
		case "boolean_literal":
			return val.Content(src), true
		case "char_literal":
			return val.Content(src), true
		}
	}
	return "", false
}

func (h *RustHandler) emitUse(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, aliases rustAliasMap) {
	def := m.Captures["use.def"]
	if def == nil || def.Node == nil {
		return
	}
	info := parseRustUse(def.Node.Content(src))
	if info.path == "" {
		return
	}
	info.path, info.source = em.ApplyImportContext(info.path, info.source)
	if info.alias != "" {
		aliases[info.alias] = normalizeRustTypeName(info.path)
	}
	line := def.StartLine + 1
	meta := basetypes.ApplyImportSourceMeta(map[string]any{basetypes.MetaPath: info.path}, info.source)
	if info.alias != "" {
		meta[basetypes.MetaAlias] = info.alias
	}
	node := &basetypes.Node{
		Kind:      basetypes.KindImport,
		Name:      info.displayName,
		FilePath:  em.FilePath,
		StartLine: line,
		EndLine:   line,
		Language:  basetypes.LanguageRust,
		Meta:      meta,
		StartCol:  def.StartCol,
		EndCol:    def.EndCol,
	}
	em.PrepareNode(node)
	em.Result.AddNode(em.PrepareNode(node))
	em.Result.AddEdge(em.Edge(basetypes.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeContains, Line: line}))
	toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: info.path, Name: info.importedName, ImportType: basetypes.ImportTypeModule, Alias: info.alias, IsResolved: true}
	basetypes.ApplyParserContextToToNode(&toNode, em.Context)
	edge := basetypes.MakeEdge(em.FileID, toNode, basetypes.EdgeImports, em.FilePath, line)
	edge.Source = info.source
	if info.alias != "" {
		edge.Alias = info.alias
	}
	em.Result.AddEdge(em.PrepareEdge(edge))
}
