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
	classID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       className,
		NodeKind:   basetypes.KindType,
		StartLine:  def.StartLine + 1,
		StartCol:   def.StartCol,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	if em.Seen[classID] {
		return
	}
	em.Seen[classID] = true
	node := &basetypes.Node{
		ID:        classID,
		Kind:      basetypes.KindType,
		Name:      className,
		FilePath:  em.FilePath,
		StartLine: def.StartLine + 1,
		EndLine:   def.EndLine + 1,
		Language:  basetypes.LanguageCpp,
		StartCol:  def.StartCol, EndCol: def.EndCol,
	}
	em.Result.AddNode(em.PrepareNode(node))
	edge := &basetypes.Edge{
		From: em.FileID, To: classID, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.Result.AddEdge(em.PrepareEdge(edge))
	h.emitCppTemplateParams(def.Node, classID, src, em.FilePath, em.Result, em.Context)
	h.extractCppInheritance(def.Node, src, em.FilePath, classID, em.Result, em.Context)
	h.walkClassBody(def.Node, src, em.FilePath, em.FileID, className, classID, em.Seen, em.Result, em.Context)
}
func (h *CppHandler) walkClassBody(classNode *sitter.Node, src []byte, filePath string, fileID string, className, classID string, seen map[string]bool, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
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
	h.walkNodeForFields(body, src, filePath, classID, className, seen, result, pc)
	h.walkNodeForMethods(body, src, filePath, fileID, className, classID, seen, result, pc)
}
func (h *CppHandler) walkNodeForMethods(node *sitter.Node, src []byte, filePath string, fileID string, className, classID string, seen map[string]bool, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	if node == nil {
		return
	}
	if node.Type() == "function_definition" || node.Type() == "function_declaration" || isCppMethodFieldDeclaration(node) {
		h.addMethodFromNode(node, src, filePath, fileID, className, classID, seen, result, pc)
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		h.walkNodeForMethods(node.NamedChild(i), src, filePath, fileID, className, classID, seen, result, pc)
	}
}

// isCppMethodFieldDeclaration identifies a class field declaration containing a function declarator.
func isCppMethodFieldDeclaration(node *sitter.Node) bool {
	if node == nil || node.Type() != "field_declaration" {
		return false
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child != nil && child.Type() == "function_declarator" {
			return true
		}
	}
	return false
}
func (h *CppHandler) addMethodFromNode(funcNode *sitter.Node, src []byte, filePath string, fileID string, className, classID string, seen map[string]bool, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	methodName := extractFuncName(funcNode, src)
	if methodName == "" {
		return
	}
	startLine := int(funcNode.StartPoint().Row) + 1
	endLine := int(funcNode.EndPoint().Row) + 1
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   filePath,
		Name:       methodName,
		NodeKind:   basetypes.KindMethod,
		StartLine:  startLine,
		StartCol:   int(funcNode.StartPoint().Column),
		TypeName:   className,
		IsResolved: true,
	}, pc)
	if seen[id] {
		return
	}
	seen[id] = true
	meta := map[string]any{basetypes.MetaReceiver: className}
	if isCppStaticMethod(funcNode) {
		meta[basetypes.MetaIsStatic] = true
	}
	h.emitCppTemplateParams(funcNode, id, src, filePath, result, pc)
	stampCppFunctionShape(funcNode, src, meta)
	ns := id
	node := &basetypes.Node{
		ID: ns, Kind: basetypes.KindMethod, Name: methodName, TypeName: className,
		FilePath: filePath, StartLine: startLine, EndLine: endLine,
		Language: basetypes.LanguageCpp, ArgCount: cppCallableArgCount(funcNode, src), Meta: meta,
		StartCol: int(funcNode.StartPoint().Column), EndCol: int(funcNode.EndPoint().Column),
	}
	basetypes.ApplyParserContextToNode(node, pc)
	result.AddNode(node)
	edgeDefines := &basetypes.Edge{
		From: fileID, To: ns, Kind: basetypes.EdgeDefines, SourceFile: filePath, Line: startLine,
	}
	basetypes.ApplyParserContextToEdge(edgeDefines, pc)
	result.AddEdge(edgeDefines)
	edgeMemberOf := &basetypes.Edge{
		From: ns, To: classID, Kind: basetypes.EdgeMemberOf, SourceFile: filePath, Line: startLine,
	}
	basetypes.ApplyParserContextToEdge(edgeMemberOf, pc)
	result.AddEdge(edgeMemberOf)
}
func (h *CppHandler) emitClassMethod(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	name := m.Captures["qfunc.name"].Text
	def := m.Captures["qfunc.def"]
	className := cppQualifiedReceiverName(def.Node, src)
	if className == "" {
		className = findEnclosingCppClass(def.Node, src)
	}
	if className == "" {
		return
	}
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       name,
		NodeKind:   basetypes.KindMethod,
		StartLine:  def.StartLine + 1,
		StartCol:   def.StartCol,
		PkgName:    em.PkgName,
		TypeName:   className,
		IsResolved: true,
	}, em.Context)
	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	meta := map[string]any{basetypes.MetaReceiver: className}
	stampCppFunctionShape(def.Node, src, meta)
	ns := id
	node := &basetypes.Node{
		ID: id, Kind: basetypes.KindMethod, Name: name, TypeName: className,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, ArgCount: cppCallableArgCount(def.Node, src), Meta: meta,
		StartCol: def.StartCol, EndCol: def.EndCol,
	}
	em.Result.AddNode(em.PrepareNode(node))
	typeID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       className,
		NodeKind:   basetypes.KindType,
		StartLine:  def.StartLine + 1,
		StartCol:   def.StartCol,
		PkgName:    em.PkgName,
		IsResolved: true,
	}, em.Context)
	edge := &basetypes.Edge{
		From: ns, To: typeID, Kind: basetypes.EdgeMemberOf, SourceFile: em.FilePath, Line: def.StartLine + 1,
	}
	em.Result.AddEdge(em.PrepareEdge(edge))
	h.emitCppFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result, em.Context)
}
func (h *CppHandler) isCppClassMethod(m prequery.QueryResult, src []byte) bool {
	def := m.Captures["func.def"]
	if def == nil || def.Node == nil {
		return false
	}
	return def.Node.Parent() != nil && def.Node.Parent().Type() == "field_declaration_list"
}
func (h *CppHandler) extractCppInheritance(classNode *sitter.Node, src []byte, filePath, classID string, result *basetypes.ExtractionResult, pc *basetypes.ParserContext) {
	if classNode == nil {
		return
	}
	for i := 0; i < int(classNode.NamedChildCount()); i++ {
		child := classNode.NamedChild(i)
		if child.Type() == "base_class_clause" {
			for _, parentName := range cppBaseTypeNames(child, src) {
				edge := &basetypes.Edge{
					From: classID, To: basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindType, Name: parentName, IsResolved: false}, pc),
					Kind: basetypes.EdgeExtends, SourceFile: filePath, Line: int(classNode.StartPoint().Row) + 1,
				}
				basetypes.ApplyParserContextToEdge(edge, pc)
				result.AddEdge(edge)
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
					return "~" + decl.Content(src)
				}
			}
		}
	}
	return ""
}
func findEnclosingCppClass(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	current := node.Parent()
	for current != nil {
		switch current.Type() {
		case "class_specifier", "struct_specifier":
			nameNode := current.ChildByFieldName("name")
			if nameNode != nil {
				return nameNode.Content(src)
			}
		}
		current = current.Parent()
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
