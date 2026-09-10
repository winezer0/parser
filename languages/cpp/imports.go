package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
	"github.com/winezer0/parser/modelutils/importclassification"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
)

func (h *CppHandler) emitInclude(m prequery.QueryResult, em *tsemitter.NodeEmitter) {
	pathCap := m.Captures["include.path"]
	if pathCap == nil {
		return
	}
	rawPath := strings.TrimSpace(pathCap.Text)
	path := strings.Trim(rawPath, "\"<>")
	line := pathCap.StartLine + 1
	importSource := cppIncludeSource(rawPath)
	path, importSource = em.ApplyImportContext(path, importSource)
	displayName := path
	if i := strings.LastIndex(path, "/"); i >= 0 {
		displayName = path[i+1:]
	}
	node := em.Node(tsemitter.NodeSpec{
		Kind: basetypes.KindImport, Name: displayName, PkgName: path,
		StartLine: line, EndLine: line, Language: basetypes.LanguageCpp,
		Meta:     importclassification.ApplyMeta(map[string]any{basetypes.MetaPath: path}, importSource),
		StartCol: pathCap.StartCol, EndCol: pathCap.EndCol,
	})
	em.Result.AddNode(node)
	em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: basetypes.ToNode{ID: node.ID, IsResolved: true},
		Kind: basetypes.EdgeContains, Line: line,
	}))
	importTarget := basetypes.ToNode{
		NodeKind: basetypes.KindImport, Name: path, PkgName: path,
		ImportType: basetypes.ImportTypeFile, Language: basetypes.LanguageCpp,
		IsResolved: false,
	}
	classification := basetypes.ImportTargetClassification(importSource)
	importsEdge := em.Edge(tsemitter.EdgeSpec{
		From: em.FileID, To: importTarget, Kind: basetypes.EdgeImports, Line: line, SourceNode: pathCap.Node,

		Meta: importclassification.ApplyMeta(map[string]any{basetypes.MetaPath: path}, importSource), Classification: basetypes.TargetClassification{ModuleClass: classification.ModuleClass, State: classification.State, Relation: classification.Relation, Evidence: classification.Evidence, Boundary: classification.Boundary},
	})
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: path, ImportPath: path, LocalName: path,
		UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageCpp, path, "", basetypes.ImportBindingKindInclude),
		StartLine: line, StartCol: pathCap.StartCol,
		BindingKind: basetypes.ImportBindingKindInclude,
	})
	em.Result.AddEdge(importsEdge)
}

func cppAnnotateStandardLibraryCalls(result *basetypes.ExtractionResult, calls []cppDeferredCall) {
	if result == nil || len(calls) == 0 {
		return
	}
	includes := make(map[string]struct{})
	for _, node := range result.Nodes {
		if node == nil || node.Kind != basetypes.KindImport {
			continue
		}
		includes[node.PkgName] = struct{}{}
	}
	packagePath := ""
	if _, ok := includes["cstdlib"]; ok {
		packagePath = "cstdlib"
	} else if _, ok := includes["stdlib.h"]; ok {
		packagePath = "cstdlib"
	}
	if packagePath == "" {
		return
	}
	for index := range calls {
		call := &calls[index]
		if call.isMember || call.name == "" || hasLocalCppCallable(result, call.name) {
			continue
		}
		if _, ok := stdlib.LookupFunction(basetypes.LanguageCpp, packagePath, call.name); !ok {
			continue
		}
		call.packagePath = packagePath
		call.moduleClass = basetypes.ModuleStandardLibrary
	}
}

func hasLocalCppCallable(result *basetypes.ExtractionResult, name string) bool {
	for _, node := range result.Nodes {
		if node == nil || (node.Kind != basetypes.KindFunction && node.Kind != basetypes.KindMethod) {
			continue
		}
		if node.Name == name {
			return true
		}
	}
	return false
}
func cppIncludeSource(rawPath string) basetypes.ModuleClass {
	if strings.HasPrefix(strings.TrimSpace(rawPath), "\"") {
		return basetypes.ModuleLocalProject
	}
	return basetypes.ModuleStandardLibrary
}
