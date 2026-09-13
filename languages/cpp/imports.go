package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/stdlib"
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
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: path, ImportPath: path, LocalName: path,
		UnitHint:  em.ImportCodeUnitHint(basetypes.LanguageCpp, path, "", basetypes.ImportBindingKindInclude),
		StartLine: line, StartCol: pathCap.StartCol,
		BindingKind:      basetypes.ImportBindingKindInclude,
		ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
		Origin:           basetypes.OriginASTResolved, ModuleClass: importSource,
	})
}

func cppAnnotateStandardLibraryCalls(result *basetypes.ExtractionResult, calls []cppDeferredCall) {
	if result == nil || len(calls) == 0 {
		return
	}
	includes := make(map[string]struct{})
	for _, binding := range result.ImportBindingFacts {
		includes[binding.ImportPath] = struct{}{}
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
