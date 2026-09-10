package typescript

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/importclassification"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

func (h *TSHandler) emitReExport(m prequery.QueryResult, em *tsemitter.NodeEmitter, src []byte) {
	pathCap := m.Captures["reexport.path"]
	if pathCap == nil {
		return
	}
	path := strings.Trim(pathCap.Text, "\"'`")
	line := pathCap.StartLine + 1
	importSource := tsImportSource(path)
	path, importSource = em.ApplyImportContext(path, importSource)
	reexportNodeID :=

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
		ID: reexportNodeID, Kind: basetypes.KindImport, Name: path,
		StartLine: line, StartCol: 0, EndLine: line, EndCol: 0, Language: basetypes.LanguageTypeScript,
		Meta: importclassification.ApplyMeta(map[string]any{basetypes.MetaPath: path, basetypes.MetaIsReexport: true}, importSource),
	})
	em.Result.AddNode(node)
	containsToNode := basetypes.ToNode{ID: reexportNodeID, IsResolved: true}
	containsEdge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: containsToNode, Kind: basetypes.EdgeContains, Line: line})
	em.Result.AddEdge(containsEdge)
	for _, binding := range tsReExportBindings(m.Captures["reexport.def"].Node.Content(src)) {
		toNode2 := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: path, Name: binding.imported, ImportType: basetypes.ImportTypeModule, Language: basetypes.LanguageTypeScript, IsResolved: false}
		reexportEdge := em.Edge(tsemitter.EdgeSpec{
			From: em.FileID, To: toNode2, Kind: basetypes.EdgeReExports, Line: line,
			Alias: binding.exported,
			Meta: map[string]any{
				basetypes.MetaImportPath: path, basetypes.MetaImportedName: binding.imported,
				basetypes.MetaBindingKind:   basetypes.ImportBindingKindReExport,
				basetypes.MetaBindingSource: basetypes.ImportBindingSourceParserHeuristic,
				basetypes.MetaBindingOrigin: basetypes.OriginASTResolved,
			}, Classification: basetypes.ImportTargetClassification(importSource)})

		em.Result.AddEdge(reexportEdge)
		em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
			RawImportPath: strings.Trim(pathCap.Text, "\"'`"), ImportPath: path,
			ImportedName: binding.imported, ExportedName: binding.exported,
			UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageTypeScript, path, binding.imported, basetypes.ImportBindingKindReExport),
			StartLine: line, StartCol: pathCap.StartCol, BindingKind: basetypes.ImportBindingKindReExport,
		})
	}
}

type tsReExportBinding struct{ imported, exported string }

func tsReExportBindings(raw string) []tsReExportBinding {
	if namespace := tsReExportNamespace(raw); namespace != "" {
		return []tsReExportBinding{{imported: "*", exported: namespace}}
	}
	open, close := strings.Index(raw, "{"), strings.LastIndex(raw, "}")
	if open < 0 || close <= open {
		return []tsReExportBinding{{imported: "*", exported: "*"}}
	}
	var result []tsReExportBinding
	for _, item := range strings.Split(raw[open+1:close], ",") {
		item = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(item), "type "))
		if item == "" {
			continue
		}
		parts := strings.SplitN(item, " as ", 2)
		binding := tsReExportBinding{imported: strings.TrimSpace(parts[0]), exported: strings.TrimSpace(parts[0])}
		if len(parts) == 2 {
			binding.exported = strings.TrimSpace(parts[1])
		}
		if binding.imported != "" && binding.exported != "" {
			result = append(result, binding)
		}
	}
	if len(result) == 0 {
		return []tsReExportBinding{{imported: "*", exported: "*"}}
	}
	return result
}

func tsReExportNamespace(raw string) string {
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
