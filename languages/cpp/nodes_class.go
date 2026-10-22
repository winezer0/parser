package cpp

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *CppHandler) emitClass(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	className := m.Captures["class.name"].Text
	def := m.Captures["class.def"]
	pkgName := cppNamespaceAt(def.Node, src)
	if pkgName == "" {
		pkgName = em.PkgName
	}
	classID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       className,
			NodeKind:   basetypes.KindType,
			StartLine:  def.StartLine + 1,
			StartCol:   def.StartCol,
			PkgName:    pkgName,
			IsResolved: true,
		})

	if em.Seen[classID] {
		return
	}
	em.Seen[classID] = true
	meta := map[string]any{}
	if friends := cppFriendOwners(def.Node, src); len(friends) > 0 {
		meta[basetypes.MetaFriendOwners] = friends
	}
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: classID, Kind: basetypes.KindType, Name: className, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, PkgName: pkgName, StartCol: def.StartCol, EndCol: def.EndCol, Meta: meta,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: def.StartLine + 1}))
	h.emitCppTemplateParams(def.Node, classID, src, em.FilePath, em.Result, em)
	h.extractCppInheritance(def.Node, src, em.FilePath, classID, em.Result, em)
	h.walkClassBody(def.Node, src, em.FilePath, em.FileID, className, classID, em.Seen, em.Result, em)
}
func (h *CppHandler) walkClassBody(classNode *sitter.Node, src []byte, filePath string, fileID string, className, classID string, seen map[string]bool, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	var body *sitter.Node
	for i := 0; i < int(classNode.NamedChildCount()); i++ {
		child := classNode.NamedChild(i)
		if child.Type() == "field_declaration_list" {
			body = child
			break
		}
	}
	if body == nil {
		return
	}
	h.walkNodeForFields(body, src, filePath, classID, className, seen, result, em)
	h.walkNodeForMethods(body, src, filePath, fileID, className, classID, seen, result, em)
}
func (h *CppHandler) walkNodeForMethods(node *sitter.Node, src []byte, filePath string, fileID string, className, classID string, seen map[string]bool, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	if node == nil {
		return
	}
	if node.Type() == "class_specifier" || node.Type() == "struct_specifier" {
		return
	}
	if node.Type() == "function_definition" || node.Type() == "function_declaration" || isCppMethodFieldDeclaration(node) {
		h.addMethodFromNode(node, src, filePath, fileID, className, classID, seen, result, em)
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		h.walkNodeForMethods(node.NamedChild(i), src, filePath, fileID, className, classID, seen, result, em)
	}
}

// isCppMethodFieldDeclaration identifies a class field declaration containing a function declarator.
func isCppMethodFieldDeclaration(node *sitter.Node) bool {
	if node == nil || node.Type() != "field_declaration" {
		return false
	}
	declarator := node.ChildByFieldName("declarator")
	for declarator != nil && (declarator.Type() == "reference_declarator" || declarator.Type() == "pointer_declarator") {
		child := declarator.ChildByFieldName("declarator")
		if child == nil && declarator.NamedChildCount() > 0 {
			child = declarator.NamedChild(0)
		}
		declarator = child
	}
	if declarator == nil || declarator.Type() != "function_declarator" {
		return false
	}
	inner := declarator.ChildByFieldName("declarator")
	return inner != nil && inner.Type() != "parenthesized_declarator"
}
func (h *CppHandler) addMethodFromNode(funcNode *sitter.Node, src []byte, filePath string, fileID string, className, classID string, seen map[string]bool, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	methodName := extractFuncName(funcNode, src)
	if methodName == "" {
		return
	}
	pkgName := cppNamespaceAt(funcNode, src)
	if pkgName == "" {
		pkgName = em.PkgName
	}
	startLine := int(funcNode.StartPoint().Row) + 1
	endLine := int(funcNode.EndPoint().Row) + 1
	id := em.ToNodeID(basetypes.ToNode{
		FilePath:   filePath,
		Name:       methodName,
		NodeKind:   basetypes.KindMethod,
		StartLine:  startLine,
		StartCol:   basetypes.SourceColumnFromTreeSitterColumn(funcNode.StartPoint().Column),
		TypeName:   className,
		PkgName:    pkgName,
		IsResolved: true,
	})
	if seen[id] {
		return
	}
	seen[id] = true
	meta := map[string]any{basetypes.MetaReceiver: className}
	if visibility := cppMemberVisibility(funcNode, src); visibility != "" {
		meta[basetypes.MetaVisibility] = visibility
	}
	if isCppStaticMethod(funcNode) {
		meta[basetypes.MetaIsStatic] = true
	}
	h.emitCppTemplateParams(funcNode, id, src, filePath, result, em)
	stampCppFunctionShape(funcNode, src, meta)
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindMethod, Name: methodName, TypeName: className,
		FilePath: filePath, PkgName: pkgName, StartLine: startLine, EndLine: endLine,
		Language: basetypes.LanguageCpp, ArgCount: cppCallableArgCount(funcNode, src), Meta: meta,
		StartCol: basetypes.SourceColumnFromTreeSitterColumn(funcNode.StartPoint().Column), EndCol: basetypes.SourceColumnFromTreeSitterColumn(funcNode.EndPoint().Column),
	})
	result.AddNode(node)
	result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: fileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true}, Kind: basetypes.EdgeDefines, Line: startLine,
	}))
	result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: node.ID, To: basetypes.ToNode{ID: classID, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: startLine,
	}))
}
func (h *CppHandler) emitClassMethod(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["qfunc.name"].Text
	def := m.Captures["qfunc.def"]
	className := cppQualifiedReceiverName(def.Node, src)
	if className == "" {
		return
	}
	id :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       name,
			NodeKind:   basetypes.KindMethod,
			StartLine:  def.StartLine + 1,
			StartCol:   def.StartCol,
			PkgName:    em.PkgName,
			TypeName:   className,
			IsResolved: true,
		})

	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	meta := map[string]any{basetypes.MetaReceiver: className}
	stampCppFunctionShape(def.Node, src, meta)
	node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindMethod, Name: name, TypeName: className,
		StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, ArgCount: cppCallableArgCount(def.Node, src), Meta: meta,
		StartCol: def.StartCol, EndCol: def.EndCol,
	})
	em.Result.AddNode(node)
	// An out-of-line definition does not emit its owning type node in this
	// file. The declaration/header extraction supplies the canonical type and
	// method identity; emitting a file-local member_of edge here would create a
	// dangling persisted endpoint and cause codeindex to reject the whole file.
	h.emitCppFunctionShapeSubGraph(node.ID, def.Node, src, em.FilePath, def.StartLine+1, em.Result, em)
}
func (h *CppHandler) isCppClassMethod(m prequery.QueryResult, src []byte) bool {
	def := m.Captures["func.def"]
	if def == nil || def.Node == nil {
		return false
	}
	return def.Node.Parent() != nil && def.Node.Parent().Type() == "field_declaration_list"
}
func (h *CppHandler) extractCppInheritance(classNode *sitter.Node, src []byte, filePath, classID string, result *basetypes.ExtractionResult, em *tsemitter.NodeEmitter) {
	if classNode == nil {
		return
	}
	for i := 0; i < int(classNode.NamedChildCount()); i++ {
		child := classNode.NamedChild(i)
		if child.Type() == "base_class_clause" {
			for _, parentName := range cppBaseTypeNames(child, src) {
				result.AddEdge(em.Edge(tsemitter.EdgeSpec{
					From: classID,
					To:   basetypes.ToNode{NodeKind: basetypes.KindType, Name: parentName, IsResolved: false},
					Kind: basetypes.EdgeExtends, Line: int(classNode.StartPoint().Row) + 1,
				}))
			}
		}
	}
}

// cppBaseTypeNames extracts parent type short names from C++ base_class_clause.  C++ base_class_clause
func cppBaseTypeNames(node *sitter.Node, src []byte) []string {
	seen := map[string]bool{}
	var names []string
	var walk func(*sitter.Node)
	walk = func(cur *sitter.Node) {
		if cur == nil {
			return
		}
		name := cppBaseTypeName(cur, src)
		if name != "" && !seen[name] {
			seen[name] = true
			names = append(names, name)
			return
		}
		for i := 0; i < int(cur.NamedChildCount()); i++ {
			walk(cur.NamedChild(i))
		}
	}
	walk(node)
	return names
}

// cppBaseTypeName extracts the parent type short name from a single AST node.  AST
func cppBaseTypeName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	if node.Type() == "type_identifier" {
		return node.Content(src)
	}
	if node.Type() != "qualified_identifier" {
		return ""
	}
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return ""
	}
	return nameNode.Content(src)
}

func extractFuncName(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child.Type() == "reference_declarator" || child.Type() == "pointer_declarator" {
			if name := extractFuncName(child, src); name != "" {
				return name
			}
		}
		if child.Type() == "function_declarator" {
			for j := 0; j < int(child.NamedChildCount()); j++ {
				decl := child.NamedChild(j)
				switch decl.Type() {
				case "identifier", "field_identifier":
					return decl.Content(src)
				case "qualified_identifier":
					nameNode := decl.ChildByFieldName("name")
					if nameNode != nil {
						return nameNode.Content(src)
					}
				case "destructor_name":
					return decl.Content(src)
				}
			}
		}
	}
	return ""
}
func isCppStaticMethod(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && child.Type() == "storage_class_specifier" {
			return true
		}
	}
	return false
}
