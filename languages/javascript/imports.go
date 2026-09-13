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
	if len(bindings) == 0 {
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: strings.Trim(pathCap.Text, "\"'`"), ImportPath: path, UnitHint: em.ImportCodeUnitHint(basetypes.LanguageJavaScript, path, "", basetypes.ImportBindingKindSideEffect), StartLine: line, StartCol: pathCap.StartCol, BindingKind: basetypes.ImportBindingKindSideEffect, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved, ModuleClass: importSource})
	}
	for _, binding := range bindings {
		if binding.Alias == "" {
			continue
		}
		importedName := binding.ImportedName
		if importedName == "" {
			importedName = "default"
		}
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: strings.Trim(pathCap.Text, "\"'`"), ImportPath: path, LocalName: binding.Alias, ImportedName: importedName, UnitHint: em.ImportCodeUnitHint(basetypes.LanguageJavaScript, path, importedName, binding.BindingKind), StartLine: line, StartCol: pathCap.StartCol, BindingKind: binding.BindingKind, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved, ModuleClass: importSource})
	}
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
	for _, binding := range jsReExportBindings(m.Captures["reexport.def"].Node.Content(src)) {
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
			RawImportPath: strings.Trim(pathCap.Text, "\"'`"), ImportPath: path,
			ImportedName: binding.imported, ExportedName: binding.exported,
			UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageJavaScript, path, binding.imported, basetypes.ImportBindingKindReExport),
			StartLine: line, StartCol: pathCap.StartCol, BindingKind: basetypes.ImportBindingKindReExport,
			ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
			Origin:           basetypes.OriginASTResolved, ModuleClass: importSource,
		})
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
	if alias == "" {
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: path, ImportPath: path, UnitHint: em.ImportCodeUnitHint(basetypes.LanguageJavaScript, path, "", basetypes.ImportBindingKindSideEffect), StartLine: line, StartCol: reqCap.StartCol, BindingKind: basetypes.ImportBindingKindSideEffect, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved, ModuleClass: importSource})
	}
	if alias != "" {
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: path, ImportPath: path, LocalName: alias, ImportedName: "", UnitHint: em.ImportCodeUnitHint(basetypes.LanguageJavaScript, path, "", basetypes.ImportBindingKindNamespace), StartLine: line, StartCol: reqCap.StartCol, BindingKind: basetypes.ImportBindingKindNamespace, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved, ModuleClass: importSource})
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
