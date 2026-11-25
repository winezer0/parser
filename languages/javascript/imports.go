package javascript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/jsts"
	"github.com/winezer0/parser/modelutils/lexical"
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
			alias := ""
			if node.NamedChildCount() > 0 {
				alias = strings.TrimSpace(node.NamedChild(0).Content(src))
			}
			if alias != "" {
				bindings = append(bindings, jsImportBinding{ImportedName: "*", Alias: alias, BindingKind: basetypes.ImportBindingKindNamespace})
			}
			return
		case "import_specifier":
			name := node.ChildByFieldName("name")
			if name != nil {
				imported := strings.Trim(strings.TrimSpace(name.Content(src)), "\"'")
				alias := imported
				if aliasNode := node.ChildByFieldName("alias"); aliasNode != nil {
					alias = strings.TrimSpace(aliasNode.Content(src))
				}
				bindings = append(bindings, jsImportBinding{ImportedName: imported, Alias: alias, BindingKind: basetypes.ImportBindingKindNamed})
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

// jsRequireBindings derives CommonJS bindings from the declarator pattern.
func jsRequireBindings(reqNode *sitter.Node, src []byte) []jsImportBinding {
	for node := reqNode; node != nil; node = node.Parent() {
		if node.Type() != "variable_declarator" {
			continue
		}
		value := node.ChildByFieldName("value")
		if value == nil || reqNode == nil || value.StartByte() != reqNode.StartByte() || value.EndByte() != reqNode.EndByte() {
			return nil
		}
		name := node.ChildByFieldName("name")
		if name == nil {
			return nil
		}
		if name.Type() == "identifier" {
			return []jsImportBinding{{Alias: name.Content(src), BindingKind: basetypes.ImportBindingKindNamespace}}
		}
		if name.Type() != "object_pattern" {
			return nil
		}
		var bindings []jsImportBinding
		for i := 0; i < int(name.NamedChildCount()); i++ {
			child := name.NamedChild(i)
			if child == nil {
				continue
			}
			switch child.Type() {
			case "shorthand_property_identifier_pattern":
				local := child.Content(src)
				bindings = append(bindings, jsImportBinding{ImportedName: local, Alias: local, BindingKind: basetypes.ImportBindingKindNamed})
			case "object_assignment_pattern", "assignment_pattern":
				if local := jsRequirePatternLocal(child, src); local != "" {
					bindings = append(bindings, jsImportBinding{ImportedName: local, Alias: local, BindingKind: basetypes.ImportBindingKindNamed})
				}
			case "pair_pattern":
				key, value := child.ChildByFieldName("key"), child.ChildByFieldName("value")
				if key != nil {
					if local := jsRequirePatternLocal(value, src); local != "" {
						bindings = append(bindings, jsImportBinding{ImportedName: key.Content(src), Alias: local, BindingKind: basetypes.ImportBindingKindNamed})
					}
				}
			}
		}
		return bindings
	}
	return nil
}

// jsRequirePatternLocal extracts a bound local name from a defaulted property pattern.
func jsRequirePatternLocal(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	switch node.Type() {
	case "identifier", "shorthand_property_identifier_pattern":
		return node.Content(src)
	case "object_assignment_pattern", "assignment_pattern":
		return jsRequirePatternLocal(node.ChildByFieldName("left"), src)
	}
	return ""
}

func (h *JSHandler) emitImport(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	pathCap := m.Captures["import.path"]
	if pathCap == nil {
		return
	}
	path := strings.Trim(pathCap.Text, "\"'`")
	line := basetypes.SourceLineFromZeroBased(pathCap.StartLine)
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
	line := basetypes.SourceLineFromZeroBased(pathCap.StartLine)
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
	line := basetypes.SourceLineFromZeroBased(reqCap.StartLine)
	importSource := jsImportSource(path)
	path, importSource = em.ApplyImportContext(path, importSource)
	bindings := jsRequireBindings(m.Captures["req.def"].Node, src)
	if len(bindings) == 0 {
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: path, ImportPath: path, UnitHint: em.ImportCodeUnitHint(basetypes.LanguageJavaScript, path, "", basetypes.ImportBindingKindSideEffect), StartLine: line, StartCol: reqCap.StartCol, BindingKind: basetypes.ImportBindingKindSideEffect, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved, ModuleClass: importSource})
	}
	for _, binding := range bindings {
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: path, ImportPath: path, LocalName: binding.Alias, ImportedName: binding.ImportedName, UnitHint: em.ImportCodeUnitHint(basetypes.LanguageJavaScript, path, binding.ImportedName, binding.BindingKind), StartLine: line, StartCol: reqCap.StartCol, BindingKind: binding.BindingKind, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved, ModuleClass: importSource})
	}
}

func jsImportSource(path string) basetypes.ModuleClass {
	if strings.HasPrefix(path, ".") || strings.HasPrefix(path, "/") {
		return basetypes.ModuleLocalProject
	}
	return basetypes.ModuleDependency
}

type jsDeferredRequire struct {
	definition *sitter.Node
	path       prequery.CapturedNode
}

// emitVisibleRequires validates the require binding before publishing CommonJS import identities.
func (h *JSHandler) emitVisibleRequires(matches []jsDeferredRequire, em *tsemitter.NodeEmitter, src []byte) error {
	if len(matches) == 0 {
		return nil
	}
	query, err := lexical.New(jsts.BuildLexicalSnapshot(em.Root, src, em.FilePath, em.Result.ImportBindingFacts))
	if err != nil {
		return err
	}
	for _, match := range matches {
		if jsts.LexicalAt(query, match.definition, "require").State == basetypes.LexicalAbsent {
			capture := prequery.QueryResult{Captures: map[string]*prequery.CapturedNode{"req.def": {Node: match.definition}, "req.path": &match.path}}
			h.emitRequire(capture, em, src)
		}
	}
	return nil
}
