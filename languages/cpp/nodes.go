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
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindPackage,
			StartLine:  def.StartLine + 1,
			StartCol:   def.StartCol,
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindPackage, Name: name, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, StartCol: def.StartCol, EndCol: def.EndCol,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
}
func (h *CppHandler) emitStruct(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["struct.name"].Text
	def := m.Captures["struct.def"]
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindType,
			StartLine:  def.StartLine + 1,
			StartCol:   def.StartCol,
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, Meta: map[string]any{basetypes.MetaKind: basetypes.SubKindStruct},
		StartCol: def.StartCol, EndCol: def.EndCol,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	h.emitCppTemplateParams(def.Node, id, src, em.FilePath, em.Result, em)
	h.extractCppInheritance(def.Node, src, em.FilePath, id, em.Result, em)
	h.walkClassBody(def.Node, src, em.FilePath, em.FileID, name, id, em.Seen, em.Result, em)
}
func (h *CppHandler) emitEnum(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
	name := m.Captures["enum.name"].Text
	def := m.Captures["enum.def"]
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindType,
			StartLine:  def.StartLine + 1,
			StartCol:   def.StartCol,
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, Meta: map[string]any{basetypes.MetaKind: basetypes.SubKindEnum},
		StartCol: def.StartCol, EndCol: def.EndCol,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
}

func (h *CppHandler) emitTypeAlias(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	def := m.Captures["alias.def"]
	name, target := cppAliasParts(def.Node, src)
	if name == "" || target == "" {
		return
	}
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath: em.FilePath, Name: name, NodeKind: basetypes.KindType,
			StartLine: def.StartLine + 1, StartCol: def.StartCol,
			PkgName: em.PkgName, IsResolved: true,
		})

	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindType, Name: name, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, StartCol: def.StartCol, EndCol: def.EndCol,
		Meta: map[string]any{basetypes.MetaTypeAlias: true, basetypes.MetaFieldType: target},
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID,
		To:   basetypes.ToNode{ID: id, IsResolved: true},
		Kind: basetypes.EdgeDefines,
		Line: def.StartLine + 1,
	}))
	toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: target, Language: basetypes.LanguageCpp, IsResolved: false}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: id, To: toNode, Kind: basetypes.EdgeAliases, Line: def.StartLine + 1, Origin: basetypes.OriginASTInferred}))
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

// cppCanonicalAliasAt follows visible aliases from the innermost lexical scope.
func cppCanonicalAliasAt(node *sitter.Node, typeName string, src []byte) string {
	if node == nil || typeName == "" {
		return typeName
	}
	root := node
	for root.Parent() != nil {
		root = root.Parent()
	}
	seen := make(map[string]bool)
	for depth := 0; depth < 8 && !seen[typeName]; depth++ {
		seen[typeName] = true
		var candidates []struct {
			scope  *sitter.Node
			target string
		}
		var walk func(*sitter.Node)
		walk = func(current *sitter.Node) {
			if current == nil {
				return
			}
			if current.Type() == "alias_declaration" {
				name, target := cppAliasParts(current, src)
				if name == typeName && target != "" && current.StartByte() < node.StartByte() {
					if scope := cppAliasScope(current); scope != nil {
						candidates = append(candidates, struct {
							scope  *sitter.Node
							target string
						}{scope, target})
					}
				}
				return
			}
			for i := 0; i < int(current.NamedChildCount()); i++ {
				walk(current.NamedChild(i))
			}
		}
		walk(root)
		candidate := ""
		for scope := node; scope != nil; scope = scope.Parent() {
			count := 0
			for _, declaration := range candidates {
				if scope.Equal(declaration.scope) {
					candidate, count = declaration.target, count+1
				}
			}
			if count > 1 {
				candidate = ""
				break
			}
			if count == 1 {
				break
			}
		}
		if candidate == "" || candidate == typeName {
			break
		}
		typeName = candidate
	}
	return typeName
}

// cppAliasScope returns the declaration's nearest C++ lexical container.
func cppAliasScope(node *sitter.Node) *sitter.Node {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "compound_statement", "namespace_definition", "field_declaration_list", "translation_unit":
			return parent
		}
	}
	return nil
}
func (h *CppHandler) emitFunction(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindFunction,
			StartLine:  def.StartLine + 1,
			StartCol:   def.StartCol,
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	meta := map[string]any{basetypes.MetaVisibility: cppFunctionVisibility(def.Node, src)}
	stampCppFunctionShape(def.Node, src, meta)
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, ArgCount: cppCallableArgCount(def.Node, src), Meta: meta,
		StartCol: def.StartCol, EndCol: def.EndCol,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	h.emitCppTemplateParams(def.Node, id, src, em.FilePath, em.Result, em)
	h.emitCppFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result, em)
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
			StartLine:  def.StartLine + 1,
			StartCol:   def.StartCol,
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindMacro, Name: name, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, StartCol: def.StartCol, EndCol: def.EndCol,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
}
func (h *CppHandler) emitOperator(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["op.name"].Text
	def := m.Captures["op.def"]
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindFunction,
			StartLine:  def.StartLine + 1,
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
		Kind: basetypes.KindFunction, Name: name, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, ArgCount: cppCallableArgCount(def.Node, src), Meta: meta,
		StartCol: def.StartCol, EndCol: def.EndCol,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: id, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	h.emitCppTemplateParams(def.Node, id, src, em.FilePath, em.Result, em)
}
