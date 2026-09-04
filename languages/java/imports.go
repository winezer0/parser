package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

func (h *JavaHandler) emitImport(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	pathCap := m.Captures["import.path"]
	if pathCap == nil {
		return
	}
	importPath := strings.ReplaceAll(pathCap.Text, ".", "/")
	declaration := ""
	if def := m.Captures["import.def"]; def != nil && def.Node != nil {
		declaration = strings.TrimSpace(def.Node.Content(src))
		importPath = javaImportPath(declaration, importPath)
	}
	line := pathCap.StartLine + 1
	importSource := javaImportSource(pathCap.Text)
	importPath, importSource = em.ApplyImportContext(importPath, importSource)
	packagePath, importedName, bindingKind := javaImportBinding(importPath)
	importID := basetypes.ToNodeIDWithContext(basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       importPath,
		NodeKind:   basetypes.KindImport,
		StartLine:  line,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}, em.Context)

	node := &basetypes.Node{
		ID: importID, Kind: basetypes.KindImport, Name: importPath,
		FilePath: em.FilePath, StartLine: line, EndLine: line, Language: basetypes.LanguageJava,
		Meta: basetypes.ApplyImportClassificationMeta(map[string]any{basetypes.MetaPath: importPath}, importSource),
	}
	em.Result.AddNode(em.PrepareNode(node))

	toNode1 := basetypes.ToNode{ID: importID, IsResolved: true}
	edge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: toNode1, Kind: basetypes.EdgeContains, Line: line})
	em.Result.AddEdge(em.PrepareEdge(edge))

	toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: importPath, Name: "", ImportType: basetypes.ImportTypePackage, IsResolved: true}
	toNode.PkgName = importPath
	basetypes.ApplyParserContextToToNode(&toNode, em.Context)
	edgeImport := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: toNode, Kind: basetypes.EdgeImports, Line: line})
	basetypes.ImportTargetClassification(importSource).ApplyToEdge(edgeImport)
	edgeImport.Meta = map[string]any{basetypes.MetaBindingKind: bindingKind}
	em.Result.AddEdge(em.PrepareEdge(edgeImport))
	if importedName != "" {
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
			ImportPath: packagePath, LocalName: importedName, ImportedName: importedName,
			StartLine: line, BindingKind: bindingKind,
			ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
			Origin:           basetypes.OriginASTResolved,
		})
	}
}

func javaImportPath(declaration, fallback string) string {
	declaration = strings.TrimSpace(strings.TrimSuffix(declaration, ";"))
	declaration = strings.TrimPrefix(declaration, "import")
	declaration = strings.TrimSpace(strings.TrimPrefix(declaration, "static"))
	if declaration == "" {
		return fallback
	}
	return strings.ReplaceAll(declaration, ".", "/")
}

func javaImportBinding(importPath string) (string, string, string) {
	last := strings.LastIndex(importPath, "/")
	if last < 0 || last == len(importPath)-1 {
		return importPath, "", basetypes.ImportBindingKindParser
	}
	name := importPath[last+1:]
	kind := basetypes.ImportBindingKindParser
	if name == "*" {
		kind = basetypes.ImportBindingKindWildcard
	}
	return importPath, name, kind
}

func javaImportSource(path string) basetypes.ModuleClass {
	if strings.HasPrefix(path, "java.") || strings.HasPrefix(path, "javax.") {
		return basetypes.ModuleStandardLibrary
	}
	return basetypes.ModuleUnknown
}
