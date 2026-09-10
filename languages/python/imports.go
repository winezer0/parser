package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/importclassification"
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
	meta := importclassification.ApplyMeta(map[string]any{
		basetypes.MetaPath: name,
	}, importSource)
	node := em.Node(tsemitter.NodeSpec{
		Kind: basetypes.KindImport, Name: displayName, FilePath: em.FilePath,
		StartLine: line, EndLine: line, Language: basetypes.LanguagePython, Meta: meta,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: basetypes.ToNodeFromID(node.ID), Kind: basetypes.EdgeContains,
		SourceFile: em.FilePath, Line: line,
	}))
	importToNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: name, Name: name, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguagePython, IsResolved: false, Alias: alias}
	localName := displayName
	if alias != "" {
		localName = alias
	} else if i := strings.IndexByte(name, '.'); i >= 0 {
		localName = name[:i]
	}
	importMeta := map[string]any{
		basetypes.MetaImportPath:     name,
		basetypes.MetaImportedName:   localName,
		basetypes.MetaBindingKind:    basetypes.ImportBindingKindPackage,
		basetypes.MetaBindingSource:  basetypes.ImportBindingSourceParserHeuristic,
		basetypes.MetaBindingOrigin:  basetypes.OriginASTResolved,
		basetypes.MetaImportStartCol: int(stmt.StartPoint().Column),
	}
	importEdge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: importToNode, Kind: basetypes.EdgeImports, Line: line, SourceNode: stmt, Meta: importMeta, Classification: basetypes.ImportTargetClassification(importSource), Alias: alias})

	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: name, ImportPath: name, LocalName: localName, ImportedName: "", UnitHint: em.ImportCodeUnitHint(basetypes.LanguagePython, name, "", basetypes.ImportBindingKindPackage), StartLine: line, StartCol: int(stmt.StartPoint().Column), BindingKind: basetypes.ImportBindingKindPackage})
	em.Result.AddEdge(importEdge)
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
	meta := importclassification.ApplyMeta(map[string]any{
		basetypes.MetaPath: module,
	}, importSource)
	node := em.Node(tsemitter.NodeSpec{
		Kind: basetypes.KindImport, Name: module, FilePath: em.FilePath,
		StartLine: line, EndLine: line, Language: basetypes.LanguagePython, Meta: meta,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: basetypes.ToNodeFromID(node.ID), Kind: basetypes.EdgeContains,
		SourceFile: em.FilePath, Line: line,
	}))
	moduleToNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: module, Name: module, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguagePython, IsResolved: false}
	edgeMeta := map[string]any(nil)
	if len(bindings) == 0 && pyImportFromHasWildcard(stmt, src) {
		edgeMeta = map[string]any{basetypes.MetaBindingKind: basetypes.ImportBindingKindWildcard}
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
			RawImportPath: moduleCap.Content(src), ImportPath: module, ImportedName: "*",
			UnitHint:  em.ImportCodeUnitHint(basetypes.LanguagePython, module, "*", basetypes.ImportBindingKindWildcard),
			StartLine: line, StartCol: int(moduleCap.StartPoint().Column), BindingKind: basetypes.ImportBindingKindWildcard,
		})
	}
	edge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: moduleToNode, Kind: basetypes.EdgeImports, Line: line, SourceNode: stmt, Meta: edgeMeta, Classification: basetypes.ImportTargetClassification(importSource)})

	for _, binding := range bindings {
		if binding.Alias == "" {
			continue
		}
		importedName := binding.ImportedName
		if importedName == "" {
			importedName = binding.Alias
		}
		if importedName != "*" {
			em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: moduleCap.Content(src), ImportPath: module, LocalName: binding.Alias, ImportedName: importedName, UnitHint: em.ImportCodeUnitHint(basetypes.LanguagePython, module, importedName, basetypes.ImportBindingKindNamed), StartLine: line, BindingKind: basetypes.ImportBindingKindNamed})
		}
	}
	em.Result.AddEdge(edge)
	for _, binding := range bindings {
		bindingToNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: module, Name: binding.ImportedName, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguagePython, IsResolved: false, Alias: binding.Alias}
		var bindingMeta map[string]any
		if binding.Alias != "" && binding.Alias != binding.ImportedName {
			bindingMeta = map[string]any{
				basetypes.MetaImportedName: binding.ImportedName,
				basetypes.MetaImportPath:   module,
			}
		}
		bindingEdge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: bindingToNode, Kind: basetypes.EdgeImports, Line: line, SourceNode: stmt, Meta: bindingMeta, Classification: basetypes.ImportTargetClassification(importSource), Alias: binding.Alias})

		em.Result.AddEdge(bindingEdge)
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
