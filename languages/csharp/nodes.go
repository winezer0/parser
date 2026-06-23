package csharp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langutils2 "github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *CSharpHandler) emitNamespace(m prequery.QueryResult, em *basetypes.NodeEmitter) {
	nameCap := m.Captures["ns.name"]
	if nameCap == nil {
		return
	}
	name := nameCap.Text
	def := m.Captures["ns.def"]
	id := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindPackage, name)
	if !em.TryAddID(id) {
		return
	}
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: id, Kind: basetypes.KindPackage, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCSharp,
	})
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
	id := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, nodeKind, name)
	if !em.TryAddID(id) {
		return
	}
	meta := map[string]any{basetypes.MetaKind: kind}
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: id, Kind: nodeKind, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCSharp, Meta: meta,
	})
	em.AddEdge(em.FileID, basetypes.ToNode{ID: id, IsResolved: true}, basetypes.EdgeDefines, def.StartLine+1)
	if tp := m.Captures[kind+".type_params"]; tp != nil {
		langutils2.EmitGenericParams(string(id), tp.Node, src, em, def.StartLine+1, "type_parameter")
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
	id := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindMethod, name)
	if !em.TryAddID(id) {
		return
	}
	meta := map[string]any{basetypes.MetaReceiver: className}
	stampCSharpFunctionShape(def.Node, src, meta)
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: id, Kind: basetypes.KindMethod, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCSharp, ArgCount: langutils2.CountFieldNamedChildren(def.Node, "parameters"), Meta: meta,
	})
	typeID := csharpContainerID(em.FilePath, container, src)
	em.AddMemberOfEdge(id, typeID, def.StartLine+1)
	if tp := m.Captures["method.type_params"]; tp != nil {
		langutils2.EmitGenericParams(string(id), tp.Node, src, em, def.StartLine+1, "type_parameter")
	}
	emitCSFunctionShapeSubGraph(string(id), def.Node, src, em.FilePath, def.StartLine+1, em.Result)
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
	id := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindMethod, ".ctor")
	if !em.TryAddID(id) {
		return
	}
	meta := map[string]any{basetypes.MetaReceiver: className, basetypes.MetaIsConstructor: true}
	stampCSharpFunctionShape(def.Node, src, meta)
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: id, Kind: basetypes.KindMethod, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCSharp, ArgCount: langutils2.CountFieldNamedChildren(def.Node, "parameters"), Meta: meta,
	})
	typeID := csharpContainerID(em.FilePath, container, src)
	em.AddMemberOfEdge(id, typeID, def.StartLine+1)
	emitCSFunctionShapeSubGraph(string(id), def.Node, src, em.FilePath, def.StartLine+1, em.Result)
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
	id := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindField, name)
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
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: id, Kind: basetypes.KindField, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCSharp, Meta: meta,
	})
	typeID := csharpContainerID(em.FilePath, container, src)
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
	id := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindField, name)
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
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: id, Kind: basetypes.KindField, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCSharp, Meta: meta,
	})
	typeID := csharpContainerID(em.FilePath, container, src)
	em.AddMemberOfEdge(id, typeID, def.StartLine+1)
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
	importID := basetypes.BuildNodeID(em.FilePath, line, 0, basetypes.KindImport, info.displayName)
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: importID, Kind: basetypes.KindImport, Name: info.displayName,
		FilePath: em.FilePath, StartLine: line, EndLine: line,
		Language: basetypes.LanguageCSharp, Meta: meta,
	})
	em.AddEdge(em.FileID, basetypes.ToNode{ID: importID, IsResolved: true}, basetypes.EdgeContains, line)
	toNode := buildCSharpImportToNode(info)
	edge := basetypes.MakeEdge(em.FileID, toNode, basetypes.EdgeImports, em.FilePath, line)
	if info.alias != "" {
		edge.Alias = info.alias
	}
	em.Result.Edges = append(em.Result.Edges, edge)
}

func (h *CSharpHandler) emitContainerTypeRelations(node *sitter.Node, src []byte, filePath string, fromID basetypes.NodeString, kind string, result *basetypes.ExtractionResult) {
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
		toNode := langutils2.BuildSymbolToNode(name, basetypes.LanguageCSharp, toKind)
		result.Edges = append(result.Edges, basetypes.MakeEdge(fromID, toNode, edgeKind, filePath, int(baseList.StartPoint().Row)+1))
	}
}
