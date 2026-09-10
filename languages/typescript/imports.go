package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/importclassification"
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
	importNodeID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       path,
			NodeKind:   basetypes.KindImport,
			StartLine:  line,
			StartCol:   0,
			PkgName:    em.PkgName,
			IsResolved: true,
		})

	node := em.Node(tsemitter.NodeSpec{
		ID: importNodeID, Kind: basetypes.KindImport, Name: path,
		StartLine: line, StartCol: 0, EndLine: line, EndCol: 0, Language: basetypes.LanguageTypeScript,
		Meta: importclassification.ApplyMeta(map[string]any{basetypes.MetaPath: path}, importSource),
	})
	em.Result.AddNode(node)
	bindings := tsImportBindings(m.Captures["import.def"].Node, src)
	containsToNode := basetypes.ToNode{ID: importNodeID, IsResolved: true}
	containsEdge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: containsToNode, Kind: basetypes.EdgeContains, Line: line})
	em.Result.AddEdge(containsEdge)
	importToNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: path, Name: path, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageTypeScript, IsResolved: false}
	var importMeta map[string]any
	if len(bindings) == 0 {
		importMeta = map[string]any{basetypes.MetaBindingKind: basetypes.ImportBindingKindSideEffect}
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: strings.Trim(pathCap.Text, "\"'`"), ImportPath: path, UnitHint: em.ImportCodeUnitHint(basetypes.LanguageTypeScript, path, "", basetypes.ImportBindingKindSideEffect), StartLine: line, StartCol: pathCap.StartCol, BindingKind: basetypes.ImportBindingKindSideEffect})
	}
	importEdge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: importToNode, Kind: basetypes.EdgeImports, Line: line, SourceNode: pathCap.Node, Meta: importMeta, Classification: basetypes.ImportTargetClassification(importSource)})

	em.Result.AddEdge(importEdge)
	for _, binding := range bindings {
		importedName := binding.ImportedName
		if importedName == "" {
			importedName = "default"
		}
		if binding.Alias != "" {
			em.Result.AddImportBindingFact(basetypes.ImportBindingFact{RawImportPath: strings.Trim(pathCap.Text, "\"'`"), ImportPath: path, LocalName: binding.Alias, ImportedName: importedName, UnitHint: em.ImportCodeUnitHint(basetypes.LanguageTypeScript, path, importedName, binding.BindingKind), StartLine: line, StartCol: pathCap.StartCol, BindingKind: binding.BindingKind})
		}
		if binding.Alias != "" {
			imports[binding.Alias] = path
		}
		if binding.ImportedName == "default" {
			toNode3 := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: path, Name: path, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageTypeScript, IsResolved: false}
			edge3 := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: toNode3, Kind: basetypes.EdgeImports, Line: line, SourceNode: pathCap.Node, Classification: basetypes.ImportTargetClassification(importSource), Alias: binding.Alias})

			em.Result.AddEdge(edge3)
			continue
		}
		toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: path, Name: binding.ImportedName, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageTypeScript, IsResolved: false}
		aliasMeta := map[string]any(nil)
		if binding.Alias != "" && binding.Alias != binding.ImportedName {
			aliasMeta = map[string]any{
				basetypes.MetaImportedName: binding.ImportedName,
				basetypes.MetaImportPath:   path,
			}
		}
		alias := ""
		if binding.Alias != "" && binding.Alias != binding.ImportedName {
			alias = binding.Alias
		}
		edge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: toNode, Kind: basetypes.EdgeImports, Line: line, SourceNode: pathCap.Node, Meta: aliasMeta, Classification: basetypes.ImportTargetClassification(importSource), Alias: alias})
		em.Result.AddEdge(edge)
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
	importNodeID := em.ToNodeID(basetypes.ToNode{
		FilePath: em.FilePath, Name: rawPath, NodeKind: basetypes.KindImport,
		StartLine: line, PkgName: em.PkgName, IsResolved: true,
	})
	em.Result.AddNode(em.Node(tsemitter.NodeSpec{
		ID: importNodeID, Kind: basetypes.KindImport, Name: rawPath,
		StartLine: line, Language: basetypes.LanguageTypeScript,
		Meta: importclassification.ApplyMeta(map[string]any{basetypes.MetaPath: importPath}, importSource),
	}))
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: basetypes.ToNode{ID: importNodeID, IsResolved: true}, Kind: basetypes.EdgeContains, Line: line}))
	target := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: importPath, Name: rawPath, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageTypeScript, IsResolved: false}
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: target, Kind: basetypes.EdgeImports, Line: line, SourceNode: pathCap.Node, Meta: map[string]any{basetypes.MetaBindingKind: basetypes.ImportBindingKindDynamic}, Classification: basetypes.ImportTargetClassification(importSource)}))
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: rawPath, ImportPath: importPath,
		UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageTypeScript, importPath, "", basetypes.ImportBindingKindDynamic),
		StartLine: line, StartCol: pathCap.StartCol, BindingKind: basetypes.ImportBindingKindDynamic,
	})
}

func tsImportSource(path string) basetypes.ModuleClass {
	if strings.HasPrefix(path, ".") || strings.HasPrefix(path, "/") {
		return basetypes.ModuleLocalProject
	}
	return basetypes.ModuleDependency
}
