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
	id := em.AddNodeAndDefines(basetypes.KindFunction, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, rustArgCount(def.Node))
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
	structID := em.AddNodeAndDefines(basetypes.KindType, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, nil)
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
	em.AddNodeAndDefines(basetypes.KindType, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", map[string]any{basetypes.MetaKind: "enum"}, nil)
}

func (h *RustHandler) emitTrait(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["trait.name"].Text
	def := m.Captures["trait.def"]
	if !em.TryAdd(em.DupeKey(name)) {
		return
	}
	traitID := em.AddNodeAndDefines(basetypes.KindInterface, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", nil, nil)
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
		methodID := basetypes.BuildNodeID(em.FilePath, int(child.StartPoint().Row)+1, int(child.StartPoint().Column), basetypes.KindMethod, methodName, em.PkgName, name, ac)
		if !em.TryAddID(methodID) {
			continue
		}
		meta := map[string]any{basetypes.MetaReceiver: name, basetypes.MetaImplTrait: name}
		h.stampRustFunctionShape(child, src, meta)
		em.AddNode(basetypes.KindMethod, methodName, int(child.StartPoint().Row)+1, int(child.StartPoint().Column), int(child.EndPoint().Row)+1, int(child.EndPoint().Column), name, meta, ac)
		em.AddMemberOfEdge(methodID, traitID, int(child.StartPoint().Row)+1)
		h.emitRustFunctionShapeSubGraph(methodID, child, src, em.FilePath, int(child.StartPoint().Row)+1, em.Result)
	}
}

// findTypeNodeID 在已发射的节点列表中查找指定名称的类型/接口节点 ID。
// emitImpl 中构造 ownerID 时无法确定 struct 定义的行列号，需要通过已有节点列表查找。
func findTypeNodeID(em *basetypes.NodeEmitter, typeName string) string {
	for _, n := range em.Result.Nodes {
		if n.Name == typeName && (n.Kind == basetypes.KindType || n.Kind == basetypes.KindInterface) {
			return n.ID
		}
	}
	return ""
}

func (h *RustHandler) emitImpl(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	def := m.Captures["impl.def"]
	if def == nil || def.Node == nil {
		return
	}
	typeName := normalizeRustTypeName(m.Captures["impl.type"].Text)
	if typeName == "" {
		return
	}
	// 查找已存在的类型节点 ID，避免使用 (0,0) 构造不匹配的 ID
	ownerID := findTypeNodeID(em, typeName)
	if ownerID == "" {
		return
	}
	traitCap := m.Captures["impl.trait"]
	traitName := ""
	if traitCap != nil {
		traitName = normalizeRustTypeName(traitCap.Text)
	}
	if traitName != "" {
		em.AddEdge(ownerID, basetypes.MakeToNodeSymbol(traitName, basetypes.LanguageRust, basetypes.KindInterface), basetypes.EdgeImplements, def.StartLine+1)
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
		methodID := basetypes.BuildNodeID(em.FilePath, int(child.StartPoint().Row)+1, int(child.StartPoint().Column), basetypes.KindMethod, name, em.PkgName, typeName, ac)
		if !em.TryAddID(methodID) {
			continue
		}
		meta := map[string]any{basetypes.MetaReceiver: typeName}
		if traitName != "" {
			meta[basetypes.MetaImplTrait] = traitName
		}
		h.stampRustFunctionShape(child, src, meta)
		em.AddNode(basetypes.KindMethod, name, int(child.StartPoint().Row)+1, int(child.StartPoint().Column), int(child.EndPoint().Row)+1, int(child.EndPoint().Column), typeName, meta, ac)
		em.AddMemberOfEdge(methodID, ownerID, int(child.StartPoint().Row)+1)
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
	variantID := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, def.StartCol, basetypes.KindEnumMember, name, em.PkgName, enumName, nil)
	enumID := basetypes.BuildNodeID(em.FilePath, int(enumNode.StartPoint().Row)+1, int(enumNode.StartPoint().Column), basetypes.KindType, enumName, em.PkgName, "", nil)
	em.AddNode(basetypes.KindEnumMember, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, enumName, map[string]any{basetypes.MetaReceiver: enumName}, nil)
	em.AddMemberOfEdge(variantID, enumID, def.StartLine+1)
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
	fieldID := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, def.StartCol, basetypes.KindField, name, em.PkgName, structName, nil)
	structID := basetypes.BuildNodeID(em.FilePath, int(structNode.StartPoint().Row)+1, int(structNode.StartPoint().Column), basetypes.KindType, structName, em.PkgName, "", nil)
	meta := map[string]any{basetypes.MetaReceiver: structName}
	if typeNode := def.Node.ChildByFieldName("type"); typeNode != nil {
		if typeName := normalizeRustTypeName(typeNode.Content(src)); typeName != "" {
			meta[basetypes.MetaFieldType] = typeName
		}
	}
	em.AddNode(basetypes.KindField, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, structName, meta, nil)
	em.AddMemberOfEdge(fieldID, structID, def.StartLine+1)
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
	id := em.AddNodeAndDefines(nodeKind, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", nil, nil)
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
	if info.alias != "" {
		aliases[info.alias] = normalizeRustTypeName(info.path)
	}
	line := def.StartLine + 1
	importID := basetypes.BuildNodeID(em.FilePath, line, def.StartCol, basetypes.KindImport, info.path, em.PkgName, "", nil)
	meta := map[string]any{basetypes.MetaPath: info.path, basetypes.MetaIsExternal: info.isExternal}
	if info.alias != "" {
		meta["alias"] = info.alias
	}
	node := &basetypes.Node{
		ID: importID, Kind: basetypes.KindImport, Name: info.displayName,
		FilePath: em.FilePath, StartLine: line, EndLine: line, Language: basetypes.LanguageRust,
		Meta: meta, StartCol: def.StartCol, EndCol: def.EndCol,
	}
	em.AddNodeObj(node)
	em.AddEdge(em.FileID, basetypes.ToNode{ID: importID, IsResolved: true}, basetypes.EdgeContains, line)
	toNode := basetypes.MakeToNodeIMPORTWithAlias(info.path, info.importedName, basetypes.ImportTypeModule, info.alias)
	edge := basetypes.MakeEdge(em.FileID, toNode, basetypes.EdgeImports, em.FilePath, line)
	if info.alias != "" {
		edge.Alias = info.alias
	}
	em.AddEdgeObj(edge)
}
