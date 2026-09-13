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
	path := strings.Trim(pathCap.Text, "\"'`")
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

func (h *TSHandler) emitDynamicImport(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
	pathCap := m.Captures["dynamic_import.path"]
	if pathCap == nil {
		return
	}
	rawPath := strings.TrimSpace(pathCap.Text)
	importPath := ""
	if pathCap.Node != nil && (pathCap.Node.Type() == "string" || pathCap.Node.Type() == "template_string") {
		importPath = strings.Trim(rawPath, "\"'`")
	}
	line := pathCap.StartLine + 1
	importSource := tsImportSource(importPath)
	if importPath != "" {
		importPath, importSource = em.ApplyImportContext(importPath, importSource)
	}
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: rawPath, ImportPath: importPath,
		UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageTypeScript, importPath, "", basetypes.ImportBindingKindDynamic),
		StartLine: line, StartCol: pathCap.StartCol, BindingKind: basetypes.ImportBindingKindDynamic,
		ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
		Origin:           basetypes.OriginASTResolved, ModuleClass: importSource,
	})
}

func tsImportSource(path string) basetypes.ModuleClass {
	if strings.HasPrefix(path, ".") || strings.HasPrefix(path, "/") {
		return basetypes.ModuleLocalProject
	}
	return basetypes.ModuleDependency
}
