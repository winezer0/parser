package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *CppHandler) emitNamespace(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
	name := m.Captures["ns.name"].Text
	def := m.Captures["ns.def"]
	// BuildNodeID uses def.StartCol instead of 0  def.StartCol  0
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindPackage,
		StartLine:  def.StartLine + 1,
		StartCol:   def.StartCol,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindPackage, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, StartCol: def.StartCol, EndCol: def.EndCol,
	}
	em.Result.AddNode(em.PrepareNode(node))
	edge := &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.Result.AddEdge(em.PrepareEdge(edge))
}
func (h *CppHandler) emitStruct(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["struct.name"].Text
	def := m.Captures["struct.def"]
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindType,
		StartLine:  def.StartLine + 1,
		StartCol:   def.StartCol,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindType, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, Meta: map[string]any{basetypes.MetaKind: basetypes.SubKindStruct},
		StartCol: def.StartCol, EndCol: def.EndCol,
	}
	em.Result.AddNode(em.PrepareNode(node))
	edge := &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.Result.AddEdge(em.PrepareEdge(edge))
	h.emitCppTemplateParams(def.Node, id, src, em.FilePath, em.Result, em.Context)
}
func (h *CppHandler) emitEnum(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
	name := m.Captures["enum.name"].Text
	def := m.Captures["enum.def"]
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindType,
		StartLine:  def.StartLine + 1,
		StartCol:   def.StartCol,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindType, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, Meta: map[string]any{basetypes.MetaKind: basetypes.SubKindEnum},
		StartCol: def.StartCol, EndCol: def.EndCol,
	}
	em.Result.AddNode(em.PrepareNode(node))
	edge := &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.Result.AddEdge(em.PrepareEdge(edge))
}

func (h *CppHandler) emitTypeAlias(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	def := m.Captures["alias.def"]
	name, target := cppAliasParts(def.Node, src)
	if name == "" || target == "" {
		return
	}
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath: em.FilePath, Name: name, NodeKind: basetypes.KindType,
		StartLine: def.StartLine + 1, StartCol: def.StartCol,
		PkgName: em.PkgName, IsResolved: true,
	}, em.Context)
	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindType, Name: name, FilePath: em.FilePath,
		StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, StartCol: def.StartCol, EndCol: def.EndCol,
		Meta: map[string]any{basetypes.MetaTypeAlias: true, basetypes.MetaFieldType: target},
	}
	em.Result.AddNode(em.PrepareNode(node))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID,
		To:   basetypes.ToNode{ID: id, IsResolved: true},
		Kind: basetypes.EdgeDefines,
		Line: def.StartLine + 1,
	}))
	toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, Language: basetypes.LanguageCpp, IsResolved: false}
	edge := basetypes.MakeEdge(id, toNode, basetypes.EdgeAliases, em.FilePath, def.StartLine+1)
	edge.Origin = basetypes.OriginASTInferred
	em.Result.AddEdge(em.PrepareEdge(edge))
}

func cppAliasParts(node *sitter.Node, src []byte) (string, string) {
	if node == nil {
		return "", ""
	}
	var name, target string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if name == "" && child.Type() == "type_identifier" {
			name = strings.TrimSpace(child.Content(src))
			continue
		}
		if name != "" {
			target = strings.TrimSpace(child.Content(src))
		}
	}
	return name, cppNormalizeTypeName(target)
}
func (h *CppHandler) emitFunction(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindFunction,
		StartLine:  def.StartLine + 1,
		StartCol:   def.StartCol,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	meta := map[string]any{}
	stampCppFunctionShape(def.Node, src, meta)
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindFunction, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, ArgCount: cppCallableArgCount(def.Node, src), Meta: meta,
		StartCol: def.StartCol, EndCol: def.EndCol,
	}
	em.Result.AddNode(em.PrepareNode(node))
	edge := &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.Result.AddEdge(em.PrepareEdge(edge))
	h.emitCppTemplateParams(def.Node, id, src, em.FilePath, em.Result, em.Context)
	h.emitCppFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result, em.Context)
}
func (h *CppHandler) emitMacro(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, isFunc bool) {
	var name string
	var def *prequery.CapturedNode
	if isFunc {
		name = m.Captures["macrofn.name"].Text
		def = m.Captures["macrofn.def"]
	} else {
		name = m.Captures["macro.name"].Text
		def = m.Captures["macro.def"]
	}
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindMacro,
		StartLine:  def.StartLine + 1,
		StartCol:   def.StartCol,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindMacro, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, StartCol: def.StartCol, EndCol: def.EndCol,
	}
	em.Result.AddNode(em.PrepareNode(node))
	edge := &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.Result.AddEdge(em.PrepareEdge(edge))
}
func (h *CppHandler) emitOperator(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["op.name"].Text
	def := m.Captures["op.def"]
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindFunction,
		StartLine:  def.StartLine + 1,
		StartCol:   def.StartCol,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	meta := map[string]any{basetypes.MetaIsOperator: true}
	stampCppFunctionShape(def.Node, src, meta)
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindFunction, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, ArgCount: cppCallableArgCount(def.Node, src), Meta: meta,
		StartCol: def.StartCol, EndCol: def.EndCol,
	}
	em.Result.AddNode(em.PrepareNode(node))
	edge := &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.Result.AddEdge(em.PrepareEdge(edge))
	h.emitCppTemplateParams(def.Node, id, src, em.FilePath, em.Result, em.Context)
}
