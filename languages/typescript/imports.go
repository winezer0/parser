package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type tsImportBinding struct {
	ImportedName string
	Alias        string
	BindingKind  string
}

func tsCollectChildren(node *sitter.Node, t string) []*sitter.Node {
	var out []*sitter.Node
	if node == nil {
		return out
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		if c := node.Child(i); c != nil && c.Type() == t {
			out = append(out, c)
		}
	}
	return out
}

func tsFindChildByType(node *sitter.Node, t string) *sitter.Node {
	if node == nil {
		return nil
	}
	for i := 0; i < int(node.ChildCount()); i++ {
		if c := node.Child(i); c != nil && c.Type() == t {
			return c
		}
	}
	return nil
}

func tsImportBindings(importNode *sitter.Node, src []byte) []tsImportBinding {
	var bindings []tsImportBinding
	if importNode == nil {
		return bindings
	}
	if clause := tsFindChildByType(importNode, "import_clause"); clause != nil {
		for i := 0; i < int(clause.NamedChildCount()); i++ {
			child := clause.NamedChild(i)
			if child == nil {
				continue
			}
			switch child.Type() {
			case "identifier":
				bindings = append(bindings, tsImportBinding{ImportedName: "default", Alias: child.Content(src), BindingKind: basetypes.ImportBindingKindDefault})
			case "namespace_import":
				if id := tsFindChildByType(child, "identifier"); id != nil {
					bindings = append(bindings, tsImportBinding{ImportedName: "*", Alias: id.Content(src), BindingKind: basetypes.ImportBindingKindNamespace})
				}
			case "named_imports":
				for _, spec := range tsCollectChildren(child, "import_specifier") {
					var ids []*sitter.Node
					for j := 0; j < int(spec.NamedChildCount()); j++ {
						if id := spec.NamedChild(j); id != nil && id.Type() == "identifier" {
							ids = append(ids, id)
						}
					}
					if len(ids) == 0 {
						continue
					}
					binding := tsImportBinding{ImportedName: ids[0].Content(src), Alias: ids[0].Content(src), BindingKind: basetypes.ImportBindingKindNamed}
					if len(ids) > 1 {
						binding.Alias = ids[1].Content(src)
					}
					bindings = append(bindings, binding)
				}
			}
		}
	}
	return bindings
}

func (h *TSHandler) emitImport(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte, imports map[string]string) {
	pathCap := m.Captures["import.path"]
	if pathCap == nil {
		return
	}
	path := tsStaticStringArg(pathCap.Node, src)
	if path == "" {
		return
	}
	line := pathCap.StartLine + 1
	importSource := tsImportSource(path)
	path, importSource = em.ApplyImportContext(path, importSource)
	bindings := tsImportBindings(m.Captures["import.def"].Node, src)
	if len(bindings) == 0 {
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: strings.Trim(pathCap.Text, "\"'`"), ImportPath: path, UnitHint: em.ImportCodeUnitHint(basetypes.LanguageTypeScript, path, "", basetypes.ImportBindingKindSideEffect), StartLine: line, StartCol: pathCap.StartCol, BindingKind: basetypes.ImportBindingKindSideEffect, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved, ModuleClass: importSource})
	}
	for _, binding := range bindings {
		importedName := binding.ImportedName
		if importedName == "" {
			importedName = "default"
		}
		if binding.Alias != "" {
			em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: strings.Trim(pathCap.Text, "\"'`"), ImportPath: path, LocalName: binding.Alias, ImportedName: importedName, UnitHint: em.ImportCodeUnitHint(basetypes.LanguageTypeScript, path, importedName, binding.BindingKind), StartLine: line, StartCol: pathCap.StartCol, BindingKind: binding.BindingKind, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved, ModuleClass: importSource})
		}
		if binding.Alias != "" {
			imports[binding.Alias] = path
		}
	}
}

func (h *TSHandler) emitDynamicImport(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	pathCap := m.Captures["dynamic_import.path"]
	if pathCap == nil {
		return
	}
	rawPath := strings.TrimSpace(pathCap.Text)
	importPath := ""
	if pathCap.Node != nil && pathCap.Node.Type() == "string" {
		importPath = tsStaticStringArg(pathCap.Node, src)
	} else if pathCap.Node != nil && pathCap.Node.Type() == "template_string" && !strings.Contains(rawPath, "${") && !strings.Contains(rawPath, "\\") {
		importPath = strings.Trim(rawPath, "`")
	}
	line := pathCap.StartLine + 1
	importSource := tsImportSource(importPath)
	var unitHint basetypes.CodeUnitHint
	if importPath != "" {
		importPath, importSource = em.ApplyImportContext(importPath, importSource)
		unitHint = em.ImportCodeUnitHint(basetypes.LanguageTypeScript, importPath, "", basetypes.ImportBindingKindDynamic)
	}
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: rawPath, ImportPath: importPath,
		UnitHint:  unitHint,
		StartLine: line, StartCol: pathCap.StartCol, BindingKind: basetypes.ImportBindingKindDynamic,
		ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
		Origin:           basetypes.OriginASTResolved, ModuleClass: importSource,
	})
}

func tsImportSource(path string) basetypes.ModuleClass {
	if path == "" {
		return basetypes.ModuleUnknown
	}
	if strings.HasPrefix(path, ".") || strings.HasPrefix(path, "/") {
		return basetypes.ModuleLocalProject
	}
	return basetypes.ModuleDependency
}

// tsDirectLexicalScopeBinds finds block bindings, including shared switch cases.
func tsDirectLexicalScopeBinds(scope *sitter.Node, name string, src []byte) bool {
	if scope.Type() == "switch_body" {
		return tsSwitchLexicalNames(scope, src)[name]
	}
	for i := 0; i < int(scope.NamedChildCount()); i++ {
		child := scope.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "lexical_declaration":
			if tsDeclarationBinds(child, name, src) {
				return true
			}
		case "class_declaration", "function_declaration", "generator_function_declaration":
			if tsBindingContains(child.ChildByFieldName("name"), name, src) {
				return true
			}
		}
	}
	return false
}

// tsSwitchLexicalNames collects declarations shared by all switch case arms.
func tsSwitchLexicalNames(body *sitter.Node, src []byte) map[string]bool {
	names := map[string]bool{}
	for i := 0; i < int(body.NamedChildCount()); i++ {
		arm := body.NamedChild(i)
		for j := 0; arm != nil && j < int(arm.NamedChildCount()); j++ {
			declaration := arm.NamedChild(j)
			if declaration == nil {
				continue
			}
			switch declaration.Type() {
			case "class_declaration", "function_declaration", "generator_function_declaration":
				if name := declaration.ChildByFieldName("name"); name != nil {
					names[name.Content(src)] = true
				}
			case "lexical_declaration":
				for k := 0; k < int(declaration.NamedChildCount()); k++ {
					if item := declaration.NamedChild(k); item != nil {
						collectTSClosureBindingPattern(item.ChildByFieldName("name"), src, names)
					}
				}
			}
		}
	}
	return names
}

// tsSwitchCallBindingType keeps case declarations in the shared switch scope.
func tsSwitchCallBindingType(scope, call *sitter.Node, name string, src []byte) (string, bool) {
	for i := 0; i < int(scope.NamedChildCount()); i++ {
		arm := scope.NamedChild(i)
		if arm == nil || (arm.Type() != "switch_case" && arm.Type() != "switch_default") {
			continue
		}
		typeName, found := tsScopeCallBindingType(arm, call, name, src)
		if !found {
			continue
		}
		if call.StartByte() >= arm.StartByte() && call.StartByte() < arm.EndByte() {
			return typeName, true
		}
		return "", true
	}
	return "", tsDirectLexicalScopeBinds(scope, name, src)
}
