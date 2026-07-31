package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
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
