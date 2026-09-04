package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// csAddMemberNode emits member nodes and automatically fills in PkgName/TypeName/QualName
func csAddMemberNode(em *tsemitter.NodeEmitter, name string, kind basetypes.NodeKind, startLine, endLine int, argCount *basetypes.ArityRange, meta map[string]any, typeName string) string {
	n := &basetypes.Node{
		Kind: kind, Name: name,
		FilePath: em.FilePath, StartLine: startLine, EndLine: endLine,
		Language: basetypes.LanguageCSharp, ArgCount: argCount, Meta: meta,
		PkgName: em.PkgName, TypeName: typeName,
	}
	em.PrepareNode(n)
	if !em.TryAddID(n.ID) {
		return ""
	}
	n.UpdateQualName(name, kind)
	return em.Result.AddNode(em.PrepareNode(n))
}

func (h *CSharpHandler) emitNamespace(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
	nameCap := m.Captures["ns.name"]
	if nameCap == nil {
		return
	}
	name := nameCap.Text
	def := m.Captures["ns.def"]
	node := &basetypes.Node{
		Kind:      basetypes.KindPackage,
		Name:      name,
		FilePath:  em.FilePath,
		StartLine: def.StartLine + 1,
		EndLine:   def.EndLine + 1,
		Language:  basetypes.LanguageCSharp,
		PkgName:   em.PkgName,
	}
	em.PrepareNode(node)
	if !em.TryAddID(node.ID) {
		return
	}
	em.Result.AddNode(em.PrepareNode(node))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
}

func (h *CSharpHandler) emitContainer(m prequery.QueryResult, kind string, nodeKind basetypes.NodeKind, em *tsemitter.NodeEmitter, src []byte) {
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
	meta := map[string]any{basetypes.MetaKind: kind}
	elems := &basetypes.Node{
		Kind:      nodeKind,
		Name:      name,
		PkgName:   em.PkgName,
		FilePath:  em.FilePath,
		StartLine: def.StartLine + 1,
		EndLine:   def.EndLine + 1,
		Language:  basetypes.LanguageCSharp,
		Meta:      meta,
	}
	em.PrepareNode(elems)
	if !em.TryAddID(elems.ID) {
		return
	}
	elems.UpdateQualName(name, nodeKind)

	em.Result.AddNode(em.PrepareNode(elems))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: elems.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	if tp := m.Captures[kind+".type_params"]; tp != nil {
		langutils.EmitGenericParams(elems.ID, tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
	h.emitContainerTypeRelations(def.Node, src, em.FilePath, elems.ID, kind, em.Result)
}

func (h *CSharpHandler) emitMethod(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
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
	meta := map[string]any{basetypes.MetaReceiver: className}
	if isStaticMember(def.Node, src) {
		meta[basetypes.MetaIsStatic] = true
	}
	stampCSharpFunctionShape(def.Node, src, meta)
	id := csAddMemberNode(em, name, basetypes.KindMethod, def.StartLine+1, def.EndLine+1,
		langutils.CountFieldParameterRange(def.Node, "parameters", src), meta, className)
	if id == "" {
		return
	}
	typeID := csharpContainerID(em.FilePath, container, src, em.PkgName, em.Context)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: typeID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1}))
	if tp := m.Captures["method.type_params"]; tp != nil {
		langutils.EmitGenericParams(id, tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
	h.emitCSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em)
}

func (h *CSharpHandler) emitConstructor(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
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
	meta := map[string]any{basetypes.MetaReceiver: className, basetypes.MetaIsConstructor: true}
	stampCSharpFunctionShape(def.Node, src, meta)
	id := csAddMemberNode(em, name, basetypes.KindMethod, def.StartLine+1, def.EndLine+1,
		langutils.CountFieldParameterRange(def.Node, "parameters", src), meta, className)
	if id == "" {
		return
	}
	typeID := csharpContainerID(em.FilePath, container, src, em.PkgName, em.Context)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: typeID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1}))
	h.emitCSFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em)
}

func (h *CSharpHandler) emitField(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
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
	meta := map[string]any{basetypes.MetaReceiver: className}
	if isStaticMember(m.Captures["field.def"].Node, src) {
		meta[basetypes.MetaIsStatic] = true
	}
	if typeNode := def.Node.ChildByFieldName("type"); typeNode != nil {
		if typeName := strings.TrimSpace(typeNode.Content(src)); typeName != "" {
			meta[basetypes.MetaFieldType] = typeName
		}
	}
	id := csAddMemberNode(em, name, basetypes.KindField, def.StartLine+1, def.EndLine+1, nil, meta, className)
	if id == "" {
		return
	}
	typeID := csharpContainerID(em.FilePath, container, src, em.PkgName, em.Context)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: typeID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1}))
}

func (h *CSharpHandler) emitProperty(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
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
	meta := map[string]any{basetypes.MetaReceiver: className}
	if isStaticMember(m.Captures["prop.def"].Node, src) {
		meta[basetypes.MetaIsStatic] = true
	}
	if typeNode := def.Node.ChildByFieldName("type"); typeNode != nil {
		if typeName := strings.TrimSpace(typeNode.Content(src)); typeName != "" {
			meta[basetypes.MetaFieldType] = typeName
		}
	}
	id := csAddMemberNode(em, name, basetypes.KindField, def.StartLine+1, def.EndLine+1, nil, meta, className)
	if id == "" {
		return
	}
	typeID := csharpContainerID(em.FilePath, container, src, em.PkgName, em.Context)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: basetypes.ToNode{ID: typeID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: def.StartLine + 1}))
}

// emitLocalVariable emits local variables declared as KindVariable nodes
// Reference Go emitVar: Generating KindVariable nodes + EdgeDefines (from file nodes)
func (h *CSharpHandler) emitLocalVariable(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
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
	nodeAuto219 := em.Node(tsemitter.NodeSpec{Kind: basetypes.KindVariable, Name: name, StartLine: def.StartLine + 1, StartCol: def.StartCol, EndLine: def.EndLine + 1, EndCol: def.EndCol, TypeName: "", Meta: meta, ArgCount: nil})
	em.Result.AddNode(nodeAuto219)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: nodeAuto219.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
}

func (h *CSharpHandler) emitUsing(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, aliases csharpAliasMap) {
	def := m.Captures["using.def"]
	if def == nil || def.Node == nil {
		return
	}
	info := parseCSharpUsing(def.Node.Content(src))
	if info.path == "" {
		return
	}
	info.path, info.source = em.ApplyImportContext(info.path, info.source)
	if info.alias != "" {
		aliases[info.alias] = resolveCSharpTypeReference(info.path, nil)
	}
	line := def.StartLine + 1
	meta := basetypes.ApplyImportClassificationMeta(map[string]any{basetypes.MetaPath: info.path}, info.source)
	node := &basetypes.Node{
		Kind:      basetypes.KindImport,
		Name:      info.displayName,
		FilePath:  em.FilePath,
		StartLine: line,
		EndLine:   line,
		Language:  basetypes.LanguageCSharp,
		Meta:      meta,
		PkgName:   em.PkgName,
	}
	em.PrepareNode(node)
	em.Result.AddNode(em.PrepareNode(node))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeContains, Line: line}))
	toNode := buildCSharpImportToNode(info)
	basetypes.ApplyParserContextToToNode(&toNode, em.Context)
	edge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: toNode, Kind: basetypes.EdgeImports, Line: line})
	basetypes.ImportTargetClassification(info.source).ApplyToEdge(edge)
	if info.alias != "" {
		edge.Alias = info.alias
	}
	localName := info.alias
	if localName == "" {
		localName = info.importedName
	}
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		ImportPath: info.path, LocalName: localName, ImportedName: info.importedName,
		StartLine: line, StartCol: def.StartCol,
		BindingKind: basetypes.ImportBindingKindParser,
	})
	em.Result.AddEdge(em.PrepareEdge(edge))
}

func (h *CSharpHandler) emitContainerTypeRelations(node *sitter.Node, src []byte, filePath string, fromID string, kind string, result *basetypes.ExtractionResult) {
	em := tsemitter.NewNodeEmitter(nil, filePath, "", basetypes.LanguageCSharp, result)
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
		edge := em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: edgeKind, Line: int(baseList.StartPoint().Row) + 1})
		if edgeKind == basetypes.EdgeImplements {
			basetypes.SetRelationSubtype(edge, basetypes.RelationSubtypeInterfaceImpl)
		}
		result.AddEdge(edge)
	}
}
