package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type jsImportBinding struct {
	ImportedName string
	Alias        string
	BindingKind  string
}

func jsImportBindings(importNode *sitter.Node, src []byte) []jsImportBinding {
	if importNode == nil {
		return nil
	}
	var bindings []jsImportBinding
	var walk func(node *sitter.Node)
	walk = func(node *sitter.Node) {
		if node == nil {
			return
		}
		switch node.Type() {
		case "namespace_import":
			alias := lastIdentifier(node, src)
			if alias != "" {
				bindings = append(bindings, jsImportBinding{ImportedName: "*", Alias: alias, BindingKind: basetypes.ImportBindingKindNamespace})
			}
			return
		case "import_specifier":
			first := firstIdentifier(node, src)
			last := lastIdentifier(node, src)
			if last != "" {
				binding := jsImportBinding{ImportedName: first, Alias: last, BindingKind: basetypes.ImportBindingKindNamed}
				if binding.ImportedName == "" {
					binding.ImportedName = last
				}
				bindings = append(bindings, binding)
			}
			return
		case "identifier":
			if parent := node.Parent(); parent != nil && parent.Type() == "import_clause" {
				alias := strings.TrimSpace(node.Content(src))
				if alias != "" {
					bindings = append(bindings, jsImportBinding{Alias: alias, BindingKind: basetypes.ImportBindingKindDefault})
				}
				return
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i))
		}
	}
	walk(importNode)
	seen := make(map[string]struct{}, len(bindings))
	result := make([]jsImportBinding, 0, len(bindings))
	for _, binding := range bindings {
		if binding.Alias == "" {
			continue
		}
		key := binding.ImportedName + "\x00" + binding.Alias
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, binding)
	}
	return result
}

func firstIdentifier(node *sitter.Node, src []byte) string {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "identifier" {
			return strings.TrimSpace(child.Content(src))
		}
		if value := firstIdentifier(child, src); value != "" {
			return value
		}
	}
	return ""
}

func lastIdentifier(node *sitter.Node, src []byte) string {
	for i := int(node.NamedChildCount()) - 1; i >= 0; i-- {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "identifier" {
			return strings.TrimSpace(child.Content(src))
		}
		if value := lastIdentifier(child, src); value != "" {
			return value
		}
	}
	return ""
}

func jsRequireAlias(reqNode *sitter.Node, src []byte) string {
	for node := reqNode; node != nil; node = node.Parent() {
		if nameNode := node.ChildByFieldName("name"); nameNode != nil {
			name := strings.TrimSpace(nameNode.Content(src))
			if name != "" && name != "require" {
				return name
			}
		}
		if node.Type() == "variable_declarator" {
			break
		}
	}
	if reqNode == nil {
		return ""
	}
	for i := 0; i < int(reqNode.NamedChildCount()); i++ {
		child := reqNode.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "identifier" {
			name := strings.TrimSpace(child.Content(src))
			if name != "require" {
				return name
			}
		}
	}
	return ""
}

func (h *JSHandler) emitImport(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	pathCap := m.Captures["import.path"]
	if pathCap == nil {
		return
	}
	path := strings.Trim(pathCap.Text, "\"'`")
	line := pathCap.StartLine + 1
	importSource := jsImportSource(path)
	path, importSource = em.ApplyImportContext(path, importSource)
	bindings := jsImportBindings(m.Captures["import.def"].Node, src)
	meta := basetypes.ApplyImportClassificationMeta(map[string]any{basetypes.MetaPath: path}, importSource)
	importNodeID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       path,
			NodeKind:   basetypes.KindImport,
			StartLine:  line,
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		})

	em.Result.AddNode(em.Node(tsemitter.NodeSpec{
		ID: importNodeID, Kind: basetypes.KindImport, Name: path, FilePath: em.FilePath,
		StartLine: line, StartCol: 0, EndLine: line, EndCol: 0,
		Language: basetypes.LanguageJavaScript, Meta: meta,
	}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: importNodeID, IsResolved: true}, Kind: basetypes.EdgeContains, Line: line}))
	moduleImportToNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: path, Name: path, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageJavaScript, IsResolved: false}
	edgeMeta := map[string]any(nil)
	if len(bindings) == 0 {
		edgeMeta = map[string]any{basetypes.MetaBindingKind: basetypes.ImportBindingKindSideEffect}
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: strings.Trim(pathCap.Text, "\"'`"), ImportPath: path, StartLine: line, StartCol: pathCap.StartCol, BindingKind: basetypes.ImportBindingKindSideEffect})
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: moduleImportToNode, Kind: basetypes.EdgeImports, Line: line, SourceNode: pathCap.Node, Meta: edgeMeta, Classification: basetypes.ImportTargetClassification(importSource)})

	em.Result.AddEdge(edge)
	for _, binding := range bindings {
		if binding.Alias == "" {
			continue
		}
		importedName := binding.ImportedName
		if importedName == "" {
			importedName = "default"
		}
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: strings.Trim(pathCap.Text, "\"'`"), ImportPath: path, LocalName: binding.Alias, ImportedName: importedName, StartLine: line, BindingKind: binding.BindingKind})
		bindingImportToNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: path, Name: binding.ImportedName, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageJavaScript, IsResolved: false, Alias: binding.Alias}
		bindingMeta := map[string]any(nil)
		if binding.ImportedName != "" && binding.ImportedName != binding.Alias {
			bindingMeta = map[string]any{
				basetypes.MetaImportedName: binding.ImportedName,
				basetypes.MetaImportPath:   path,
			}
		}
		bindingEdge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: bindingImportToNode, Kind: basetypes.EdgeImports, Line: line, SourceNode: pathCap.Node, Meta: bindingMeta, Classification: basetypes.ImportTargetClassification(importSource), Alias: binding.Alias})

		em.Result.AddEdge(bindingEdge)
	}
}

func (h *JSHandler) emitDynamicImport(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
	pathCap := m.Captures["import.path"]
	if pathCap == nil {
		return
	}
	path := strings.Trim(pathCap.Text, "\"'`")
	line := pathCap.StartLine + 1
	importSource := jsImportSource(path)
	path, importSource = em.ApplyImportContext(path, importSource)
	importNodeID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       path,
			NodeKind:   basetypes.KindImport,
			StartLine:  line,
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		})

	em.Result.AddNode(em.Node(tsemitter.NodeSpec{
		ID: importNodeID, Kind: basetypes.KindImport, Name: path, FilePath: em.FilePath,
		StartLine: line, StartCol: 0, EndLine: line, EndCol: 0, Language: basetypes.LanguageJavaScript,
		Meta: basetypes.ApplyImportClassificationMeta(map[string]any{basetypes.MetaPath: path}, importSource),
	}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: importNodeID, IsResolved: true}, Kind: basetypes.EdgeContains, Line: line}))

	toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: path, Name: path, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageJavaScript, IsResolved: false}
	edge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: toNode, Kind: basetypes.EdgeImports, Line: line, SourceNode: pathCap.Node, Meta: map[string]any{basetypes.MetaBindingKind: basetypes.ImportBindingKindDynamic}, Classification: basetypes.ImportTargetClassification(importSource)})

	em.Result.AddEdge(edge)
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: strings.Trim(pathCap.Text, "\"'`"), ImportPath: path, StartLine: line, StartCol: pathCap.StartCol, BindingKind: basetypes.ImportBindingKindDynamic})
}

func (h *JSHandler) emitReExport(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	pathCap := m.Captures["reexport.path"]
	if pathCap == nil {
		return
	}
	path := strings.Trim(pathCap.Text, "\"'`")
	line := pathCap.StartLine + 1
	importSource := jsImportSource(path)
	path, importSource = em.ApplyImportContext(path, importSource)
	reexportNodeID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       path,
			NodeKind:   basetypes.KindImport,
			StartLine:  line,
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		})

	em.Result.AddNode(em.Node(tsemitter.NodeSpec{
		ID: reexportNodeID, Kind: basetypes.KindImport, Name: path, FilePath: em.FilePath,
		StartLine: line, StartCol: 0, EndLine: line, EndCol: 0, Language: basetypes.LanguageJavaScript,
		Meta: basetypes.ApplyImportClassificationMeta(map[string]any{
			basetypes.MetaPath: path, basetypes.MetaIsReexport: true,
		}, importSource),
	}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: reexportNodeID, IsResolved: true}, Kind: basetypes.EdgeContains, Line: line}))
	for _, binding := range jsReExportBindings(m.Captures["reexport.def"].Node.Content(src)) {
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
			RawImportPath: strings.Trim(pathCap.Text, "\"'`"), ImportPath: path,
			ImportedName: binding.imported, ExportedName: binding.exported,
			StartLine: line, StartCol: pathCap.StartCol, BindingKind: basetypes.ImportBindingKindReExport,
		})
		toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: path, Name: binding.imported, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageJavaScript, IsResolved: false}
		reexportEdge := em.Edge(tsemitter.EdgeSpec{
			From: em.FileID, To: toNode, Kind: basetypes.EdgeReExports, Line: line,
			Meta: map[string]any{
				basetypes.MetaImportPath: path, basetypes.MetaImportedName: binding.imported,
				basetypes.MetaBindingKind:   basetypes.ImportBindingKindReExport,
				basetypes.MetaBindingSource: basetypes.ImportBindingSourceParserHeuristic,
				basetypes.MetaBindingOrigin: basetypes.OriginASTResolved,
			}, Alias: binding.exported, Classification: basetypes.ImportTargetClassification(importSource)})

		em.Result.AddEdge(reexportEdge)
	}
}

type jsReExportBinding struct{ imported, exported string }

func jsReExportBindings(raw string) []jsReExportBinding {
	if namespace := jsReExportNamespace(raw); namespace != "" {
		return []jsReExportBinding{{imported: "*", exported: namespace}}
	}
	open, close := strings.Index(raw, "{"), strings.LastIndex(raw, "}")
	if open < 0 || close <= open {
		return []jsReExportBinding{{imported: "*", exported: "*"}}
	}
	var result []jsReExportBinding
	for _, item := range strings.Split(raw[open+1:close], ",") {
		item = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(item), "type "))
		if item == "" {
			continue
		}
		parts := strings.SplitN(item, " as ", 2)
		binding := jsReExportBinding{imported: strings.TrimSpace(parts[0]), exported: strings.TrimSpace(parts[0])}
		if len(parts) == 2 {
			binding.exported = strings.TrimSpace(parts[1])
		}
		if binding.imported != "" && binding.exported != "" {
			result = append(result, binding)
		}
	}
	if len(result) == 0 {
		return []jsReExportBinding{{imported: "*", exported: "*"}}
	}
	return result
}

func jsReExportNamespace(raw string) string {
	marker := strings.Index(raw, "* as ")
	if marker < 0 {
		return ""
	}
	rest := strings.TrimSpace(raw[marker+len("* as "):])
	if from := strings.Index(rest, " from "); from >= 0 {
		rest = rest[:from]
	}
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func (h *JSHandler) emitRequire(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	reqCap := m.Captures["req.path"]
	if reqCap == nil {
		return
	}
	path := strings.Trim(reqCap.Text, "\"'`")
	line := reqCap.StartLine + 1
	importSource := jsImportSource(path)
	path, importSource = em.ApplyImportContext(path, importSource)
	alias := jsRequireAlias(m.Captures["req.def"].Node, src)
	meta := basetypes.ApplyImportClassificationMeta(map[string]any{basetypes.MetaPath: path}, importSource)
	importNodeID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       path,
			NodeKind:   basetypes.KindImport,
			StartLine:  line,
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		})

	em.Result.AddNode(em.Node(tsemitter.NodeSpec{
		ID: importNodeID, Kind: basetypes.KindImport, Name: path, FilePath: em.FilePath,
		StartLine: line, StartCol: 0, EndLine: line, EndCol: 0,
		Language: basetypes.LanguageJavaScript, Meta: meta,
	}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: importNodeID, IsResolved: true}, Kind: basetypes.EdgeContains, Line: line}))
	importToNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: path, Name: path, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageJavaScript, IsResolved: false, Alias: alias}
	var edgeMeta map[string]any
	if alias == "" {
		edgeMeta = map[string]any{basetypes.MetaBindingKind: basetypes.ImportBindingKindSideEffect}
	}
	importEdge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: importToNode, Kind: basetypes.EdgeImports, Line: line, SourceNode: reqCap.Node, Meta: edgeMeta, Classification: basetypes.ImportTargetClassification(importSource), Alias: alias})

	em.Result.AddEdge(importEdge)
	if alias != "" {
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{ImportPath: path, LocalName: alias, ImportedName: "", StartLine: line, StartCol: reqCap.StartCol, BindingKind: basetypes.ImportBindingKindNamespace})
	}
}

func jsImportPathLeaf(path string) string {
	path = strings.TrimSuffix(path, "/")
	if index := strings.LastIndexAny(path, "/\\"); index >= 0 {
		path = path[index+1:]
	}
	if index := strings.LastIndex(path, "."); index > 0 {
		path = path[index+1:]
	}
	return path
}

func jsImportSource(path string) basetypes.ModuleClass {
	if strings.HasPrefix(path, ".") || strings.HasPrefix(path, "/") {
		return basetypes.ModuleLocalProject
	}
	return basetypes.ModuleDependency
}
