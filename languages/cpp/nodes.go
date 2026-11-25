package cpp

import (
	"fmt"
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
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindPackage,
			StartLine:  basetypes.SourceLineFromZeroBased(def.StartLine),
			StartCol:   def.StartCol,
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindPackage, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), EndLine: basetypes.SourceLineFromZeroBased(def.EndLine),
		Language: basetypes.LanguageCpp, StartCol: def.StartCol, EndCol: def.EndCol,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
}
func (h *CppHandler) emitStruct(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["struct.name"].Text
	def := m.Captures["struct.def"]
	meta := map[string]any{basetypes.MetaKind: basetypes.SubKindStruct}
	at := cppDeclarationIdentity(meta, m.Captures["struct.name"].Node)
	qualName := cppSourcePath(def.Node, src)
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindType,
			StartLine:  at.Line,
			StartCol:   at.Column,
			QualName:   qualName,
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindType, Name: name, QualName: qualName, StartLine: at.Line, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine),
		Language: basetypes.LanguageCpp, Meta: meta,
		StartCol: at.Column, EndCol: def.EndCol,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	h.emitCppTemplateParams(def.Node, id, src, em)
	h.extractCppInheritance(def.Node, src, id, em)
	h.walkClassBody(def.Node, &cppClassProjection{source: src, em: em, name: cppSourcePath(def.Node, src), id: id})
}
func (h *CppHandler) emitEnum(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["enum.name"].Text
	def := m.Captures["enum.def"]
	meta := map[string]any{basetypes.MetaKind: basetypes.SubKindEnum}
	at := cppDeclarationIdentity(meta, m.Captures["enum.name"].Node)
	qualName := cppSourcePath(def.Node, src)
	if qualName != "" {
		qualName += "::"
	}
	qualName += name
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindType,
			StartLine:  at.Line,
			StartCol:   at.Column,
			QualName:   qualName,
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindType, Name: name, QualName: qualName, StartLine: at.Line, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine),
		Language: basetypes.LanguageCpp, Meta: meta,
		StartCol: at.Column, EndCol: def.EndCol,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
}

func (h *CppHandler) emitTypeAlias(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	def := m.Captures["alias.def"]
	name, target := cppAliasParts(def.Node, src)
	if name == "" || target == "" {
		return
	}
	meta := map[string]any{basetypes.MetaTypeAlias: true, basetypes.MetaFieldType: target}
	at := cppDeclarationIdentity(meta, def.Node.ChildByFieldName("name"))
	qualName := cppSourcePath(def.Node, src)
	if qualName != "" {
		qualName += "::"
	}
	qualName += name
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath: em.FilePath, Name: name, NodeKind: basetypes.KindType,
			StartLine: at.Line, StartCol: at.Column, QualName: qualName,
			PkgName: em.PkgName, IsResolved: true,
		})

	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindType, Name: name, QualName: qualName, StartLine: at.Line, EndLine: basetypes.SourceLineFromZeroBased(def.EndLine),
		Language: basetypes.LanguageCpp, StartCol: at.Column, EndCol: def.EndCol,
		Meta: meta,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID,
		To:   basetypes.ToNode{ID: id, IsResolved: true},
		Kind: basetypes.EdgeDefines,
		Line: basetypes.SourceLineFromZeroBased(def.StartLine),
	}))
	toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, Language: basetypes.LanguageCpp, IsResolved: false}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeAliases, Line: basetypes.SourceLineFromZeroBased(def.StartLine), Origin: basetypes.OriginASTInferred}))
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

// cppNamespaceAt returns the lexical namespace containing a declaration.
func cppNamespaceAt(node *sitter.Node, src []byte) string {
	var names []string
	for current := node; current != nil; current = current.Parent() {
		if current.Type() != "namespace_definition" {
			continue
		}
		name := current.ChildByFieldName("name")
		if name == nil {
			continue
		}
		text := strings.TrimSpace(name.Content(src))
		if text != "" {
			names = append([]string{text}, names...)
		}
	}
	return strings.Join(names, "::")
}

func (h *CppHandler) emitFunction(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["func.name"].Text
	nameToken := m.Captures["func.name"]
	def := m.Captures["func.def"]
	qualName := name
	if namespace := cppNamespaceAt(def.Node, src); namespace != "" {
		qualName = namespace + "::" + name
	}
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindFunction,
			StartLine:  basetypes.SourceLineFromZeroBased(nameToken.StartLine),
			StartCol:   nameToken.StartCol,
			QualName:   qualName,
			ArgCount:   cppCallableArgCount(def.Node, src),
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	meta := map[string]any{basetypes.MetaVisibility: cppFunctionVisibility(def.Node, src), basetypes.MetaLexicalDeclaration: fmt.Sprintf("%d:%d", basetypes.SourceLineFromZeroBased(nameToken.StartLine), nameToken.StartCol)}
	stampCppFunctionShape(def.Node, src, meta)
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindFunction, Name: name, QualName: qualName, StartLine: basetypes.SourceLineFromZeroBased(nameToken.StartLine), EndLine: basetypes.SourceLineFromZeroBased(def.EndLine),
		Language: basetypes.LanguageCpp, ArgCount: cppCallableArgCount(def.Node, src), Meta: meta,
		StartCol: nameToken.StartCol, EndCol: def.EndCol,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	h.emitCppTemplateParams(def.Node, id, src, em)
	h.emitCppFunctionShapeSubGraph(id, def.Node, src, basetypes.SourceLineFromZeroBased(def.StartLine), em)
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
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindMacro,
			StartLine:  basetypes.SourceLineFromZeroBased(def.StartLine),
			StartCol:   def.StartCol,
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindMacro, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), EndLine: basetypes.SourceLineFromZeroBased(def.EndLine),
		Language: basetypes.LanguageCpp, StartCol: def.StartCol, EndCol: def.EndCol,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
}
func (h *CppHandler) emitOperator(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["op.name"].Text
	def := m.Captures["op.def"]
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindFunction,
			StartLine:  basetypes.SourceLineFromZeroBased(def.StartLine),
			StartCol:   def.StartCol,
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	meta := map[string]any{basetypes.MetaIsOperator: true}
	stampCppFunctionShape(def.Node, src, meta)
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindFunction, Name: name, StartLine: basetypes.SourceLineFromZeroBased(def.StartLine), EndLine: basetypes.SourceLineFromZeroBased(def.EndLine),
		Language: basetypes.LanguageCpp, ArgCount: cppCallableArgCount(def.Node, src), Meta: meta,
		StartCol: def.StartCol, EndCol: def.EndCol,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: basetypes.SourceLineFromZeroBased(def.StartLine)}))
	h.emitCppTemplateParams(def.Node, id, src, em)
}
