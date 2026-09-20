package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (h *PyHandler) emitImport(
	stmt *sitter.Node, src []byte,
	em *tsemitter.NodeEmitter,
	imports map[string]string,
) {
	name, alias := pyImportNameAndAlias(stmt, src)
	if name == "" {
		return
	}
	line := int(stmt.StartPoint().Row) + 1
	importSource := pyImportSource(name)
	name, importSource = em.ApplyImportContext(name, importSource)
	displayName := name
	if i := strings.LastIndex(name, "."); i >= 0 {
		displayName = name[i+1:]
	}
	localName := displayName
	if alias != "" {
		localName = alias
	} else if i := strings.IndexByte(name, '.'); i >= 0 {
		localName = name[:i]
	}
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: name, ImportPath: name, LocalName: localName, ImportedName: "", UnitHint: em.ImportCodeUnitHint(basetypes.LanguagePython, name, "", basetypes.ImportBindingKindPackage), StartLine: line, StartCol: basetypes.SourceColumnFromTreeSitterColumn(stmt.StartPoint().Column), BindingKind: basetypes.ImportBindingKindPackage, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved, ModuleClass: importSource})
	firstSegment := displayName
	if alias != "" {
		firstSegment = alias
	} else if i := strings.IndexByte(name, '.'); i >= 0 {
		firstSegment = name[:i]
	}
	if _, exists := imports[firstSegment]; !exists {
		imports[firstSegment] = name
	}
}

func pyImportNameAndAlias(stmt *sitter.Node, src []byte) (string, string) {
	if stmt == nil {
		return "", ""
	}
	if nameNode := stmt.ChildByFieldName("name"); nameNode != nil && nameNode.Type() == "dotted_name" {
		return nameNode.Content(src), ""
	}
	for i := 0; i < int(stmt.NamedChildCount()); i++ {
		child := stmt.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "dotted_name":
			return child.Content(src), ""
		case "aliased_import":
			var modulePath, alias string
			for j := 0; j < int(child.NamedChildCount()); j++ {
				part := child.NamedChild(j)
				if part == nil {
					continue
				}
				switch part.Type() {
				case "dotted_name":
					modulePath = part.Content(src)
				case "identifier":
					alias = part.Content(src)
				}
			}
			if modulePath != "" {
				return modulePath, alias
			}
		}
	}
	return "", ""
}

type pyImportBinding struct {
	ImportedName string
	Alias        string
}

func (h *PyHandler) emitImportFrom(
	stmt *sitter.Node, src []byte,
	em *tsemitter.NodeEmitter,
	imports map[string]string,
) {
	moduleCap := stmt.ChildByFieldName("module_name")
	if moduleCap == nil {
		return
	}
	module := moduleCap.Content(src)
	bindings := pyImportFromBindings(stmt, src)
	line := int(moduleCap.StartPoint().Row) + 1
	importSource := pyImportSource(module)
	module, importSource = em.ApplyImportContext(module, importSource)
	if len(bindings) == 0 && pyImportFromHasWildcard(stmt, src) {
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
			RawImportPath: moduleCap.Content(src), ImportPath: module, ImportedName: "*",
			UnitHint:  em.ImportCodeUnitHint(basetypes.LanguagePython, module, "*", basetypes.ImportBindingKindWildcard),
			StartLine: line, StartCol: basetypes.SourceColumnFromTreeSitterColumn(moduleCap.StartPoint().Column), BindingKind: basetypes.ImportBindingKindWildcard,
			ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
			Origin:           basetypes.OriginASTResolved, ModuleClass: importSource,
		})
	}
	for _, binding := range bindings {
		if binding.Alias == "" {
			continue
		}
		importedName := binding.ImportedName
		if importedName == "" {
			importedName = binding.Alias
		}
		if importedName != "*" {
			em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: moduleCap.Content(src), ImportPath: module, LocalName: binding.Alias, ImportedName: importedName, UnitHint: em.ImportCodeUnitHint(basetypes.LanguagePython, module, importedName, basetypes.ImportBindingKindNamed), StartLine: line, StartCol: basetypes.SourceColumnFromTreeSitterColumn(moduleCap.StartPoint().Column), BindingKind: basetypes.ImportBindingKindNamed, ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved, ModuleClass: importSource})
		}
	}
	_pyImportFromWalkChildren(stmt, src, module, imports)
}

func pyImportFromHasWildcard(stmt *sitter.Node, src []byte) bool {
	if stmt == nil {
		return false
	}
	for i := 0; i < int(stmt.NamedChildCount()); i++ {
		child := stmt.NamedChild(i)
		if child != nil && child.Type() == "wildcard_import" {
			return strings.TrimSpace(child.Content(src)) == "*"
		}
	}
	return false
}

func pyImportFromBindings(stmt *sitter.Node, src []byte) []pyImportBinding {
	var bindings []pyImportBinding
	for i := 0; i < int(stmt.NamedChildCount()); i++ {
		child := stmt.NamedChild(i)
		if child == nil {
			continue
		}
		switch child.Type() {
		case "dotted_name":
			if i == 0 {
				continue
			}
			name := child.Content(src)
			if name != "" {
				bindings = append(bindings, pyImportBinding{ImportedName: name, Alias: name})
			}
		case "aliased_import":
			nameNode := child.ChildByFieldName("name")
			aliasNode := child.ChildByFieldName("alias")
			if nameNode != nil && aliasNode != nil {
				name := nameNode.Content(src)
				alias := aliasNode.Content(src)
				if name != "" && alias != "" {
					bindings = append(bindings, pyImportBinding{ImportedName: name, Alias: alias})
				}
			}
		}
	}
	return bindings
}

func lookupPyImport(name string, imports map[string]string) (string, bool) {
	if name == "" {
		return "", false
	}
	importPath, ok := imports[name]
	return importPath, ok
}

func _pyImportFromWalkChildren(
	stmt *sitter.Node, src []byte, module string,
	imports map[string]string,
) {
	for i := 0; i < int(stmt.NamedChildCount()); i++ {
		child := stmt.NamedChild(i)
		if child == nil {
			continue
		}
		ct := child.Type()
		if ct == "dotted_name" && i == 0 {
			continue
		}
		if ct == "wildcard_import" {
			continue
		}
		switch ct {
		case "dotted_name":
			name := child.Content(src)
			if name != "" {
				imports[name] = module
			}
		case "aliased_import":
			nameNode := child.ChildByFieldName("name")
			aliasNode := child.ChildByFieldName("alias")
			if nameNode != nil && aliasNode != nil {
				name := nameNode.Content(src)
				alias := aliasNode.Content(src)
				if name != "" && alias != "" {
					imports[alias] = module
				}
			}
		}
	}
}

func pyImportSource(path string) basetypes.ModuleClass {
	if isExternalPyImport(path) {
		return basetypes.ModuleDependency
	}
	return basetypes.ModuleStandardLibrary
}
