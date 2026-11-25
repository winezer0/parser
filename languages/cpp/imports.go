package cpp

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/externalapi"
	"github.com/winezer0/parser/langmeta/stdlib"
	cpplexical "github.com/winezer0/parser/languages/cpp/lexical"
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
	line := basetypes.SourceLineFromZeroBased(pathCap.StartLine)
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
		if call.isMember || call.name == "" || !cppStandardCallAbsent(result, *call) {
			continue
		}
		if _, ok := stdlib.LookupFunction(basetypes.LanguageCpp, packagePath, call.name); !ok {
			continue
		}
		call.packagePath = packagePath
		call.moduleClass = basetypes.ModuleStandardLibrary
	}
}

// cppStandardCallAbsent requires call-site lexical evidence before library classification.
func cppStandardCallAbsent(result *basetypes.ExtractionResult, call cppDeferredCall) bool {
	if result.LexicalIndex == nil || call.node == nil {
		return false
	}
	return result.LexicalIndex.Lookup(call.name, cpplexical.Position(call.node)).State == basetypes.LexicalAbsent
}
func cppIncludeSource(rawPath string) basetypes.ModuleClass {
	if strings.HasPrefix(strings.TrimSpace(rawPath), "\"") {
		return basetypes.ModuleLocalProject
	}
	if _, found := externalapi.LookupHeader(basetypes.LanguageCpp, strings.Trim(strings.TrimSpace(rawPath), "<>")); found {
		return basetypes.ModuleDependency
	}
	return basetypes.ModuleStandardLibrary
}
