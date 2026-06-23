package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *CppHandler) emitNamespace(m prequery.QueryResult, em *basetypes.NodeEmitter) {
	name := m.Captures["ns.name"].Text
	def := m.Captures["ns.def"]
	id := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindPackage, name)
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: id, Kind: basetypes.KindPackage, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp,
	})
	em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	})
}

func (h *CppHandler) emitClass(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	className := m.Captures["class.name"].Text
	def := m.Captures["class.def"]
	classID := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindType, className)
	if em.Seen[string(classID)] {
		return
	}
	em.Seen[string(classID)] = true
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: classID, Kind: basetypes.KindType, Name: className,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp,
	})
	em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
		From: em.FileID, To: classID, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	})
	emitCppTemplateParams(def.Node, string(classID), src, em.FilePath, em.Result)
	h.extractCppInheritance(def.Node, src, em.FilePath, string(classID), em.Result)
	h.walkClassBody(def.Node, src, em.FilePath, em.FileID, className, string(classID), em.Seen, em.Result)
}

func (h *CppHandler) walkClassBody(classNode *sitter.Node, src []byte, filePath string, fileID basetypes.NodeString, className, classID string, seen map[string]bool, result *basetypes.ExtractionResult) {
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
	h.walkNodeForFields(body, src, filePath, classID, className, seen, result)
	h.walkNodeForMethods(body, src, filePath, fileID, className, classID, seen, result)
}

func (h *CppHandler) walkNodeForMethods(node *sitter.Node, src []byte, filePath string, fileID basetypes.NodeString, className, classID string, seen map[string]bool, result *basetypes.ExtractionResult) {
	if node == nil {
		return
	}
	if node.Type() == "function_definition" {
		h.addMethodFromNode(node, src, filePath, fileID, className, classID, seen, result)
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		h.walkNodeForMethods(node.NamedChild(i), src, filePath, fileID, className, classID, seen, result)
	}
}

func (h *CppHandler) addMethodFromNode(funcNode *sitter.Node, src []byte, filePath string, fileID basetypes.NodeString, className, classID string, seen map[string]bool, result *basetypes.ExtractionResult) {
	methodName := extractFuncName(funcNode, src)
	if methodName == "" {
		return
	}
	startLine := int(funcNode.StartPoint().Row) + 1
	endLine := int(funcNode.EndPoint().Row) + 1
	id := string(basetypes.BuildNodeID(filePath, startLine, 0, basetypes.KindMethod, methodName))
	if seen[id] {
		return
	}
	seen[id] = true
	meta := map[string]any{basetypes.MetaReceiver: className}
	if isCppStaticMethod(funcNode) {
		meta[basetypes.MetaIsStatic] = true
	}
	emitCppTemplateParams(funcNode, id, src, filePath, result)
	stampCppFunctionShape(funcNode, src, meta)
	ns := basetypes.NodeString(id)
	result.Nodes = append(result.Nodes, &basetypes.Node{
		ID: ns, Kind: basetypes.KindMethod, Name: methodName,
		FilePath: filePath, StartLine: startLine, EndLine: endLine,
		Language: basetypes.LanguageCpp, ArgCount: cppCallableArgCount(funcNode, src), Meta: meta,
	})
	result.Edges = append(result.Edges, &basetypes.Edge{
		From: fileID, To: ns, Kind: basetypes.EdgeDefines, SourceFile: filePath, Line: startLine,
	})
	result.Edges = append(result.Edges, &basetypes.Edge{
		From: ns, To: basetypes.NodeString(classID), Kind: basetypes.EdgeMemberOf, SourceFile: filePath, Line: startLine,
	})
}

func (h *CppHandler) emitStruct(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["struct.name"].Text
	def := m.Captures["struct.def"]
	id := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindType, name)
	if em.Seen[string(id)] {
		return
	}
	em.Seen[string(id)] = true
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: id, Kind: basetypes.KindType, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, Meta: map[string]any{basetypes.MetaKind: "struct"},
	})
	em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	})
	emitCppTemplateParams(def.Node, string(id), src, em.FilePath, em.Result)
}

func (h *CppHandler) emitEnum(m prequery.QueryResult, em *basetypes.NodeEmitter) {
	name := m.Captures["enum.name"].Text
	def := m.Captures["enum.def"]
	id := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindType, name)
	if em.Seen[string(id)] {
		return
	}
	em.Seen[string(id)] = true
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: id, Kind: basetypes.KindType, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, Meta: map[string]any{basetypes.MetaKind: "enum"},
	})
	em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	})
}

func (h *CppHandler) emitFunction(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["func.name"].Text
	def := m.Captures["func.def"]
	id := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindFunction, name)
	if em.Seen[string(id)] {
		return
	}
	em.Seen[string(id)] = true
	meta := map[string]any{}
	stampCppFunctionShape(def.Node, src, meta)
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: id, Kind: basetypes.KindFunction, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, ArgCount: cppCallableArgCount(def.Node, src), Meta: meta,
	})
	em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	})
	emitCppTemplateParams(def.Node, string(id), src, em.FilePath, em.Result)
	emitCppFunctionShapeSubGraph(string(id), def.Node, src, em.FilePath, def.StartLine+1, em.Result)
}

func (h *CppHandler) emitClassMethod(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["qfunc.name"].Text
	def := m.Captures["qfunc.def"]
	className := cppQualifiedReceiverName(def.Node, src)
	if className == "" {
		className = findEnclosingCppClass(def.Node, src)
	}
	if className == "" {
		return
	}
	id := string(basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindMethod, name))
	if em.Seen[id] {
		return
	}
	em.Seen[id] = true
	meta := map[string]any{basetypes.MetaReceiver: className}
	stampCppFunctionShape(def.Node, src, meta)
	ns := basetypes.NodeString(id)
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: ns, Kind: basetypes.KindMethod, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, ArgCount: cppCallableArgCount(def.Node, src), Meta: meta,
	})
	typeID := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindType, className)
	em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
		From: ns, To: typeID, Kind: basetypes.EdgeMemberOf, SourceFile: em.FilePath, Line: def.StartLine + 1,
	})
	emitCppFunctionShapeSubGraph(id, def.Node, src, em.FilePath, def.StartLine+1, em.Result)
}

func (h *CppHandler) emitInclude(m prequery.QueryResult, em *basetypes.NodeEmitter) {
	pathCap := m.Captures["include.path"]
	if pathCap == nil {
		return
	}
	path := strings.Trim(pathCap.Text, "\"<>")
	line := pathCap.StartLine + 1
	displayName := path
	if i := strings.LastIndex(path, "/"); i >= 0 {
		displayName = path[i+1:]
	}
	importID := basetypes.BuildNodeID(em.FilePath, line, 0, basetypes.KindImport, path)
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: importID, Kind: basetypes.KindImport, Name: displayName,
		FilePath: em.FilePath, StartLine: line, EndLine: line, Language: basetypes.LanguageCpp,
		Meta: map[string]any{basetypes.MetaPath: path, basetypes.MetaIsExternal: !strings.HasPrefix(path, ".")},
	})
	em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
		From: em.FileID, To: importID, Kind: basetypes.EdgeContains, SourceFile: em.FilePath, Line: line,
	})
	em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
		From: em.FileID, To: importID, Kind: basetypes.EdgeImports, SourceFile: em.FilePath, Line: line,
	})
}

func (h *CppHandler) emitMacro(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte, isFunc bool) {
	var name string
	var def *prequery.CapturedNode
	if isFunc {
		name = m.Captures["macrofn.name"].Text
		def = m.Captures["macrofn.def"]
	} else {
		name = m.Captures["macro.name"].Text
		def = m.Captures["macro.def"]
	}
	id := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindMacro, name)
	if em.Seen[string(id)] {
		return
	}
	em.Seen[string(id)] = true
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: id, Kind: basetypes.KindMacro, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp,
	})
	em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	})
}

func (h *CppHandler) isCppClassMethod(m prequery.QueryResult, src []byte) bool {
	def := m.Captures["func.def"]
	if def == nil || def.Node == nil {
		return false
	}
	return def.Node.Parent() != nil && def.Node.Parent().Type() == "field_declaration_list"
}

func (h *CppHandler) extractCppInheritance(classNode *sitter.Node, src []byte, filePath, classID string, result *basetypes.ExtractionResult) {
	if classNode == nil {
		return
	}
	for i := 0; i < int(classNode.NamedChildCount()); i++ {
		child := classNode.NamedChild(i)
		if child.Type() == "base_class_clause" {
			for j := 0; j < int(child.NamedChildCount()); j++ {
				base := child.NamedChild(j)
				if base != nil && base.Type() == "type_identifier" {
					parentName := base.Content(src)
					if parentName == "" {
						continue
					}
					result.Edges = append(result.Edges, &basetypes.Edge{
						From: basetypes.NodeString(classID), To: basetypes.MakeToNodeUNRESOLVED(parentName).ToNodeID(),
						Kind: basetypes.EdgeExtends, SourceFile: filePath, Line: int(classNode.StartPoint().Row) + 1,
					})
				}
			}
		}
	}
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

func (h *CppHandler) emitOperator(m prequery.QueryResult, em *basetypes.NodeEmitter, src []byte) {
	name := m.Captures["op.name"].Text
	def := m.Captures["op.def"]
	id := basetypes.BuildNodeID(em.FilePath, def.StartLine+1, 0, basetypes.KindFunction, name)
	if em.Seen[string(id)] {
		return
	}
	em.Seen[string(id)] = true
	meta := map[string]any{basetypes.MetaIsOperator: true}
	stampCppFunctionShape(def.Node, src, meta)
	em.Result.Nodes = append(em.Result.Nodes, &basetypes.Node{
		ID: id, Kind: basetypes.KindFunction, Name: name,
		FilePath: em.FilePath, StartLine: def.StartLine + 1, EndLine: def.EndLine + 1,
		Language: basetypes.LanguageCpp, ArgCount: cppCallableArgCount(def.Node, src), Meta: meta,
	})
	em.Result.Edges = append(em.Result.Edges, &basetypes.Edge{
		From: em.FileID, To: id, Kind: basetypes.EdgeDefines, SourceFile: em.FilePath, Line: def.StartLine + 1,
	})
	emitCppTemplateParams(def.Node, string(id), src, em.FilePath, em.Result)
}
