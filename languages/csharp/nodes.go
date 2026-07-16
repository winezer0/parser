package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

// csAddMemberNode 发射成员节点并自动填充 PkgName/TypeName/QualName
func csAddMemberNode(em *basetypes.NodeEmitter, id, name string, kind basetypes.NodeKind, startLine, endLine int, argCount *int, meta map[string]any, typeName string) {
	n := &basetypes.Node{
		ID: id, Kind: kind, Name: name,
		FilePath: em.FilePath, StartLine: startLine, EndLine: endLine,
		Language: basetypes.LanguageCSharp, ArgCount: argCount, Meta: meta,
		PkgName: em.PkgName, TypeName: typeName,
	}
	if typeName != "" {
		n.QualName = em.PkgName + "." + typeName + "." + name
	} else if em.PkgName != "" {
		n.QualName = em.PkgName + "." + name
	}
	em.AddNodeObj(n)
}

func (h *CSharpHandler) emitNamespace(m prequery.QueryResult, em *basetypes.NodeEmitter) {
	nameCap := m.Captures["ns.name"]
	if nameCap == nil {
		return
	}
	name := nameCap.Text
	def := m.Captures["ns.def"]
	id := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindPackage,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()
	if !em.TryAddID(id) {
		return
	}
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindPackage, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCSharp,
	}
	em.AddNodeObj(node)
	em.AddEdge(em.FileID, basetypes.ToNode{ID: id, IsResolved: true}, basetypes.EdgeDefines, def.StartLine+1)
}

func (h *CSharpHandler) emitContainer(m prequery.QueryResult, kind string, nodeKind basetypes.NodeKind, em *basetypes.NodeEmitter, src []byte) {
	var nameCap *prequery.CapturedNode
	var def *prequery.CapturedNode
	switch kind {
	case "class":
		nameCap = m.Captures["class.name"]
		def = m.Captures["class.def"]
	case "iface":
		nameCap = m.Captures["iface.name"]
		def = m.Captures["iface.def"]
	case "struct":
		nameCap = m.Captures["struct.name"]
		def = m.Captures["struct.def"]
	case "record":
		nameCap = m.Captures["record.name"]
		def = m.Captures["record.def"]
	case basetypes.MetaEnum:
		nameCap = m.Captures["enum.name"]
		def = m.Captures["enum.def"]
	}
	if nameCap == nil || def == nil {
		return
	}
	name := nameCap.Text
	id := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   nodeKind,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()
	if !em.TryAddID(id) {
		return
	}
	meta := map[string]any{basetypes.MetaKind: kind}
	elems := &basetypes.Node{
		ID: id, Kind: nodeKind, Name: name,
		PkgName:  em.PkgName,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCSharp, Meta: meta,
	}
	elems.UpdateQualName(name, nodeKind)

	em.AddNodeObj(elems)
	em.AddEdge(em.FileID, basetypes.ToNode{ID: id, IsResolved: true}, basetypes.EdgeDefines, def.StartLine+1)
	if tp := m.Captures[kind+".type_params"]; tp != nil {
		langutils.EmitGenericParams(id, tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
	h.emitContainerTypeRelations(def.Node, src, em.FilePath, id, kind, em.Result)
}

func (h *CSharpHandler) emitMethod(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["method.name"].Text
	def := m.Captures["method.def"]
	container := findEnclosingCSharpContainerNode(def.Node)
	if container == nil {
		return
	}
	className := csharpContainerName(container, src)
	if className == "" {
		return
	}
	id := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindMethod,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   className,
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()
	if !em.TryAddID(id) {
		return
	}
	meta := map[string]any{basetypes.MetaReceiver: className}
	stampCSharpFunctionShape(def.Node, src, meta)
	csAddMemberNode(em, id, name, basetypes.KindMethod, def.StartLine+1, def.EndLine+1,
		langutils.CountFieldNamedChildren(def.Node, "parameters"), meta, className)
	typeID := csharpContainerID(em.FilePath, container, src, em.PkgName)
	em.AddMemberOfEdge(id, typeID, def.StartLine+1)
	if tp := m.Captures["method.type_params"]; tp != nil {
		langutils.EmitGenericParams(id, tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
	h.emitCSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em)
}

func (h *CSharpHandler) emitConstructor(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["ctor.name"].Text
	def := m.Captures["ctor.def"]
	container := findEnclosingCSharpContainerNode(def.Node)
	if container == nil {
		return
	}
	className := csharpContainerName(container, src)
	if className == "" {
		return
	}
	id := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       ".ctor",
		NodeKind:   basetypes.KindMethod,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   className,
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()
	if !em.TryAddID(id) {
		return
	}
	meta := map[string]any{basetypes.MetaReceiver: className, basetypes.MetaIsConstructor: true}
	stampCSharpFunctionShape(def.Node, src, meta)
	csAddMemberNode(em, id, name, basetypes.KindMethod, def.StartLine+1, def.EndLine+1,
		langutils.CountFieldNamedChildren(def.Node, "parameters"), meta, className)
	typeID := csharpContainerID(em.FilePath, container, src, em.PkgName)
	em.AddMemberOfEdge(id, typeID, def.StartLine+1)
	h.emitCSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em)
}

func (h *CSharpHandler) emitField(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["field.name"].Text
	def := m.Captures["field.def"]
	container := findEnclosingCSharpContainerNode(def.Node)
	if container == nil {
		return
	}
	className := csharpContainerName(container, src)
	if className == "" {
		return
	}
	id := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindField,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   className,
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()
	if !em.TryAddID(id) {
		return
	}
	meta := map[string]any{basetypes.MetaReceiver: className}
	if isStaticMember(m.Captures["field.def"].Node, src) {
		meta[basetypes.MetaIsStatic] = true
	}
	if typeNode := def.Node.ChildByFieldName("type"); typeNode != nil {
		if typeName := strings.TrimSpace(typeNode.Content(src)); typeName != "" {
			meta[basetypes.MetaFieldType] = typeName
		}
	}
	csAddMemberNode(em, id, name, basetypes.KindField, def.StartLine+1, def.EndLine+1, nil, meta, className)
	typeID := csharpContainerID(em.FilePath, container, src, em.PkgName)
	em.AddMemberOfEdge(id, typeID, def.StartLine+1)
}

func (h *CSharpHandler) emitProperty(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["prop.name"].Text
	def := m.Captures["prop.def"]
	container := findEnclosingCSharpContainerNode(def.Node)
	if container == nil {
		return
	}
	className := csharpContainerName(container, src)
	if className == "" {
		return
	}
	id := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindField,
		StartLine:  def.StartLine + 1,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   className,
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()
	if !em.TryAddID(id) {
		return
	}
	meta := map[string]any{basetypes.MetaReceiver: className}
	if isStaticMember(m.Captures["prop.def"].Node, src) {
		meta[basetypes.MetaIsStatic] = true
	}
	if typeNode := def.Node.ChildByFieldName("type"); typeNode != nil {
		if typeName := strings.TrimSpace(typeNode.Content(src)); typeName != "" {
			meta[basetypes.MetaFieldType] = typeName
		}
	}
	csAddMemberNode(em, id, name, basetypes.KindField, def.StartLine+1, def.EndLine+1, nil, meta, className)
	typeID := csharpContainerID(em.FilePath, container, src, em.PkgName)
	em.AddMemberOfEdge(id, typeID, def.StartLine+1)
}

// emitLocalVariable 发射局部变量声明为 KindVariable 节点
// 参考 Go emitVar：生成 KindVariable 节点 + EdgeDefines（从文件节点）
func (h *CSharpHandler) emitLocalVariable(m prequery.QueryResult, em *basetypes.NodeEmitter) {
	nameCap := m.Captures["lvar.name"]
	def := m.Captures["lvar.def"]
	if nameCap == nil || nameCap.Text == "" || def == nil {
		return
	}
	name := nameCap.Text
	meta := map[string]any{}
	if typeCap := m.Captures["lvar.type"]; typeCap != nil && typeCap.Text != "" {
		meta[basetypes.MetaFieldType] = strings.TrimSpace(typeCap.Text)
	}
	em.AddNodeAndDefines(basetypes.KindVariable, name, def.StartLine+1, def.StartCol, def.EndLine+1, def.EndCol, "", meta, nil)
}

func (h *CSharpHandler) emitUsing(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, aliases csharpAliasMap) {
	def := m.Captures["using.def"]
	if def == nil || def.Node == nil {
		return
	}
	info := parseCSharpUsing(def.Node.Content(src))
	if info.path == "" {
		return
	}
	if info.alias != "" {
		aliases[info.alias] = resolveCSharpTypeReference(info.path, nil)
	}
	line := def.StartLine + 1
	meta := map[string]any{basetypes.MetaPath: info.path, basetypes.MetaIsExternal: info.isExternal}
	if info.alias != "" {
		meta[basetypes.MetaAlias] = info.alias
	}
	importID := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       info.displayName,
		NodeKind:   basetypes.KindImport,
		StartLine:  line,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()
	node := &basetypes.Node{
		ID: importID, Kind: basetypes.KindImport, Name: info.displayName,
		FilePath: em.FilePath, StartLine: line, EndLine: line,
		Language: basetypes.LanguageCSharp, Meta: meta,
	}
	em.AddNodeObj(node)
	em.AddEdge(em.FileID, basetypes.ToNode{ID: importID, IsResolved: true}, basetypes.EdgeContains, line)
	toNode := buildCSharpImportToNode(info)
	edge := basetypes.MakeEdge(em.FileID, toNode, basetypes.EdgeImports, em.FilePath, line)
	if info.alias != "" {
		edge.Alias = info.alias
	}
	em.AddEdgeObj(edge)
}

func (h *CSharpHandler) emitContainerTypeRelations(node *sitter.Node, src []byte, filePath string, fromID string, kind string, result *basetypes.ExtractionResult) {
	baseList := node.ChildByFieldName("base_list")
	if baseList == nil {
		for index := 0; index < int(node.NamedChildCount()); index++ {
			child := node.NamedChild(index)
			if child != nil && child.Type() == "base_list" {
				baseList = child
				break
			}
		}
	}
	if baseList == nil {
		return
	}
	var names []string
	for index := 0; index < int(baseList.NamedChildCount()); index++ {
		child := baseList.NamedChild(index)
		if child == nil {
			continue
		}
		name := normalizeCSharpTypeName(child.Content(src))
		if name != "" {
			names = append(names, name)
		}
	}
	for index, name := range names {
		edgeKind := basetypes.EdgeImplements
		if kind != "iface" && index == 0 {
			edgeKind = basetypes.EdgeExtends
		}
		toKind := basetypes.KindType
		if edgeKind == basetypes.EdgeImplements {
			toKind = basetypes.KindInterface
		}
		toNode := basetypes.ToNode{Name: name, Language: basetypes.LanguageCSharp, NodeKind: toKind, IsResolved: false}
		edge := basetypes.MakeEdge(fromID, toNode, edgeKind, filePath, int(baseList.StartPoint().Row)+1)
		result.AddEdge(edge)
	}
}
