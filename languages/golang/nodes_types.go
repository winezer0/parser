package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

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
		Language: basetypes.LanguageGo, PkgName: em.PkgName,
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
	em.InitNodeID(node)
	if doc := ExtractDocAbove(src, def.StartLine, DocLangSlashSlash); doc != "" {
		node.Meta[basetypes.MetaDoc] = doc
	}
	node.Meta[basetypes.MetaVisibility] = VisibilityByCase(name)
	// type_parameters 字段位于 type_spec 节点上，type_declaration 本身没有该字段
	typeSpecNode := findGoTypeSpec(def.Node)
	if typeSpecNode != nil {
		if tparams := goTypeParamNames(typeSpecNode, src); len(tparams) > 0 {
			node.Meta[basetypes.MetaTypeParams] = tparams
			h.emitGoGenericParamNodes(node.ID, typeSpecNode, src, em, def.StartLine+1)
		}
	}
	em.Result.AddPreparedNode(em.PrepareNodeObj(node))
	edgeDefines := &basetypes.Edge{
		From: em.FileID, To: node.ID, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.Result.AddEdge(em.PrepareEdgeObj(edgeDefines))
	if isStruct {
		shape := h.emitGoStructFields(body.Node, src, node.ID, name, em.FileID, em)
		if shape != nil {
			if node.Meta == nil {
				node.Meta = map[string]any{}
			}
			node.Meta[basetypes.MetaShape] = shape
		}
		h.detectGoORMModel(body.Node, src, node.ID, name, em)
	}
	// 接口嵌入边（使用 ToNode）
	if isInterface {
		for _, embed := range extractEmbeddedInterfaceTypes(body.Node, src) {
			toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: embed, Language: basetypes.LanguageGo, IsResolved: false}
			edgeComposes := basetypes.MakeEdge(node.ID, toNode, basetypes.EdgeComposes, em.FilePath, def.StartLine+1)
			edgeComposes.Source = basetypes.SourceUnknown
			edgeComposes.Origin = basetypes.OriginASTInferred
			em.Result.AddEdge(em.PrepareEdgeObj(edgeComposes))
		}
	}
	// Newtype 继承边（使用 ToNode）
	if !isStruct && body != nil && body.Node != nil {
		if isExtendsNewtypeBody(body.Node.Type()) {
			if target := canonicalizeGoTypeRef(body.Text); target != "" {
				toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, Language: basetypes.LanguageGo, IsResolved: false}
				edge := basetypes.MakeEdge(node.ID, toNode, basetypes.EdgeExtends, em.FilePath, def.StartLine+1)
				edge.Source = basetypes.SourceUnknown
				edge.Origin = basetypes.OriginASTInferred
				em.Result.AddEdge(em.PrepareEdgeObj(edge))
			}
		}
	}
}

// emitTypeAlias 处理类型别名 type X = Y
// emitTypeAlias 处理类型别名 type X = Y
func (h *GoHandler) emitTypeAlias(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, seen map[string]bool) {
	name := m.Captures["alias.name"].Text
	if seen[name] {
		return
	}
	seen[name] = true
	def := m.Captures["alias.def"]
	node := &basetypes.Node{
		Kind:     basetypes.KindType,
		Name:     name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageGo, PkgName: em.PkgName,
		Meta: map[string]any{basetypes.MetaAlias: true},
	}
	em.InitNodeID(node)
	if doc := ExtractDocAbove(src, def.StartLine, DocLangSlashSlash); doc != "" {
		node.Meta[basetypes.MetaDoc] = doc
	}
	node.Meta[basetypes.MetaVisibility] = VisibilityByCase(name)
	if tparams := goTypeParamNames(def.Node, src); len(tparams) > 0 {
		node.Meta[basetypes.MetaTypeParams] = tparams
		h.emitGoGenericParamNodes(node.ID, def.Node, src, em, def.StartLine+1)
	}
	em.Result.AddPreparedNode(em.PrepareNodeObj(node))
	edgeDefines := &basetypes.Edge{
		From: em.FileID, To: node.ID, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.Result.AddEdge(em.PrepareEdgeObj(edgeDefines))
	// 类型别名边（使用 ToNode）
	if aliasType, ok := m.Captures["alias.type"]; ok && aliasType != nil {
		if target := canonicalizeGoTypeRef(aliasType.Text); target != "" {
			toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, Language: basetypes.LanguageGo, IsResolved: false}
			edge := basetypes.MakeEdge(node.ID, toNode, basetypes.EdgeAliases, em.FilePath, def.StartLine+1)
			edge.Source = basetypes.SourceUnknown
			edge.Origin = basetypes.OriginASTInferred
			em.Result.AddEdge(em.PrepareEdgeObj(edge))
		}
	}
}

// emitVar 发射变量节点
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
