package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/importclassification"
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
	isStatic := false
	if def := m.Captures["import.def"]; def != nil && def.Node != nil {
		declaration = strings.TrimSpace(def.Node.Content(src))
		isStatic = strings.HasPrefix(declaration, "import static")
		importPath = javaImportPath(declaration, importPath)
	}
	line := pathCap.StartLine + 1
	importSource := javaImportSource(pathCap.Text)
	importPath, importSource = em.ApplyImportContext(importPath, importSource)
	packagePath, importedName, bindingKind := javaImportBinding(importPath, isStatic)
	importID :=

		em.ToNodeID(basetypes.ToNode{
			FilePath:   em.FilePath,
			Name:       importPath,
			NodeKind:   basetypes.KindImport,
			StartLine:  line,
			StartCol:   0,
			PkgName:    em.PkgName,
			TypeName:   "",
			ArgCount:   nil,
			IsResolved: true,
		})

	node := em.Node(tsemitter.NodeSpec{
		ID: importID, Kind: basetypes.KindImport, Name: importPath,
		StartLine: line, EndLine: line, Language: basetypes.LanguageJava,
		Meta: importclassification.ApplyMeta(map[string]any{basetypes.MetaPath: importPath}, importSource),
	})
	em.Result.AddNode(node)

	toNode1 := basetypes.ToNode{ID: importID, IsResolved: true}
	edge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: toNode1, Kind: basetypes.EdgeContains, Line: line})
	em.Result.AddEdge(edge)

	toNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: importPath, Name: "", ImportType: basetypes.ImportTypePackage, IsResolved: true}
	toNode.PkgName = importPath
	edgeImport := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: toNode, Kind: basetypes.EdgeImports, Line: line, SourceNode: pathCap.Node, Meta: map[string]any{basetypes.MetaBindingKind: bindingKind}, Classification: basetypes.ImportTargetClassification(importSource)})

	em.Result.AddEdge(edgeImport)
	if importedName != "" {
		localName := importedName
		if bindingKind == basetypes.ImportBindingKindWildcard {
			localName = ""
		}
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
			RawImportPath: pathCap.Text, ImportPath: importPath, LocalName: localName, ImportedName: importedName,
			UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageJava, packagePath, "", bindingKind),
			StartLine: line, StartCol: pathCap.StartCol, BindingKind: bindingKind,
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

func javaImportBinding(importPath string, isStatic bool) (string, string, string) {
	last := strings.LastIndex(importPath, "/")
	if last < 0 || last == len(importPath)-1 {
		return importPath, "", basetypes.ImportBindingKindNamed
	}
	name := importPath[last+1:]
	kind := basetypes.ImportBindingKindNamed
	if isStatic {
		kind = basetypes.ImportBindingKindStaticMember
	}
	if name == "*" {
		kind = basetypes.ImportBindingKindWildcard
	}
	return importPath[:last], name, kind
}

func javaImportSource(path string) basetypes.ModuleClass {
	if strings.HasPrefix(path, "java.") || strings.HasPrefix(path, "javax.") {
		return basetypes.ModuleStandardLibrary
	}
	return basetypes.ModuleUnknown
}
