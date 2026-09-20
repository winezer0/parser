package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	langimports "github.com/winezer0/parser/languages/langutils/imports"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func phpUseImportType(node *sitter.Node, src []byte) string {
	declText := strings.TrimSpace(node.Content(src))
	if strings.HasPrefix(declText, "use function ") || strings.Contains(declText, "{function ") || strings.Contains(declText, ", function ") {
		return "function"
	}
	if strings.HasPrefix(declText, "use const ") || strings.Contains(declText, "{const ") || strings.Contains(declText, ", const ") {
		return "const"
	}
	return basetypes.ImportTypeModule
}

func phpUseImportParts(node *sitter.Node, src []byte) (string, string, string) {
	text := strings.TrimSpace(node.Content(src))
	text = strings.TrimPrefix(text, "use ")
	text = strings.TrimPrefix(text, "function ")
	text = strings.TrimPrefix(text, "const ")
	text = strings.TrimSuffix(text, ";")
	if idx := strings.Index(text, "{"); idx >= 0 {
		text = strings.TrimSpace(text[:idx])
	}
	alias := ""
	if idx := strings.LastIndex(text, " as "); idx >= 0 {
		alias = strings.TrimSpace(text[idx+4:])
		text = strings.TrimSpace(text[:idx])
	}
	fullPath := strings.TrimSpace(text)
	fullPath = strings.TrimPrefix(fullPath, "\\")
	importedName := fullPath
	if idx := strings.LastIndex(importedName, "\\"); idx >= 0 {
		importedName = importedName[idx+1:]
	}
	return fullPath, importedName, alias
}

func phpGroupUseClauses(node *sitter.Node, src []byte) []string {
	text := strings.TrimSpace(node.Content(src))
	text = strings.TrimPrefix(text, "use ")
	text = strings.TrimPrefix(text, "function ")
	text = strings.TrimPrefix(text, "const ")
	text = strings.TrimSuffix(text, ";")
	open := strings.Index(text, "{")
	close := strings.LastIndex(text, "}")
	if open < 0 || close <= open {
		return nil
	}
	prefix := strings.TrimSuffix(strings.TrimSpace(text[:open]), "\\")
	body := text[open+1 : close]
	parts := strings.Split(body, ",")
	clauses := make([]string, 0, len(parts))
	for _, part := range parts {
		clause := strings.TrimSpace(part)
		if clause == "" {
			continue
		}
		clauses = append(clauses, prefix+"\\"+clause)
	}
	return clauses
}

func (h *PhpHandler) emitPHPImport(em *tsemitter.NodeEmitter, sourceNode *sitter.Node, fullPath, importedName, alias, importType string) {
	line := int(sourceNode.StartPoint().Row) + 1
	importSource := basetypes.ModuleUnknown
	fullPath, importSource = em.ApplyImportContext(fullPath, importSource)
	localName := alias
	if localName == "" {
		localName = importedName
	}
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: fullPath, ImportPath: fullPath, LocalName: localName, ImportedName: importedName,
		UnitHint:  em.ImportCodeUnitHint(basetypes.LanguagePHP, fullPath, importedName, basetypes.ImportBindingKindNamed),
		StartLine: line, StartCol: basetypes.SourceColumnFromTreeSitterColumn(sourceNode.StartPoint().Column), BindingKind: basetypes.ImportBindingKindNamed,
		ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
		Origin:           basetypes.OriginASTResolved,
		ModuleClass:      importSource,
	})
}

func (h *PhpHandler) extractUseImport(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	importType := phpUseImportType(node, src)
	groupClauses := phpGroupUseClauses(node, src)
	if len(groupClauses) > 0 {
		for _, clause := range groupClauses {
			fullPath, importedName, alias := phpUseImportPartsFromText(clause)
			h.emitPHPImport(em, node, fullPath, importedName, alias, importType)
		}
		return
	}
	fullPath, importedName, alias := phpUseImportParts(node, src)
	if fullPath == "" {
		return
	}
	h.emitPHPImport(em, node, fullPath, importedName, alias, importType)
}

func phpUseImportPartsFromText(text string) (string, string, string) {
	alias := ""
	if idx := strings.LastIndex(text, " as "); idx >= 0 {
		alias = strings.TrimSpace(text[idx+4:])
		text = strings.TrimSpace(text[:idx])
	}
	fullPath := strings.TrimSpace(text)
	fullPath = strings.TrimPrefix(fullPath, "\\")
	importedName := fullPath
	if idx := strings.LastIndex(importedName, "\\"); idx >= 0 {
		importedName = importedName[idx+1:]
	}
	return fullPath, importedName, alias
}

func (h *PhpHandler) extractRequireInclude(node *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	evaluated := langimports.EvaluatePHPIncludePath(node, src, em.FilePath)
	if !evaluated.Static || evaluated.ImportPath == "" {
		return
	}
	path := evaluated.ImportPath
	rawPath := evaluated.RawExpression
	line := int(node.StartPoint().Row) + 1
	importSource := basetypes.ModuleLocalProject
	if evaluated.OutsideProject {
		importSource = basetypes.ModuleSystem
	}
	path, importSource = em.ApplyImportContext(path, importSource)
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: rawPath, ImportPath: path, StartLine: line,
		UnitHint: em.ImportCodeUnitHint(basetypes.LanguagePHP, path, "", basetypes.ImportBindingKindInclude),
		StartCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), BindingKind: basetypes.ImportBindingKindInclude,
		ResolutionSource: basetypes.ImportBindingSourceParserHeuristic, Origin: basetypes.OriginASTResolved,
		ModuleClass: importSource,
	})
}

// phpExtractStringContent recursively finds the first string_content node in the AST node and returns its text.
func phpExtractStringContent(node *sitter.Node, src []byte) string {
	if node.Type() == "string_content" {
		return node.Content(src)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		if result := phpExtractStringContent(node.NamedChild(i), src); result != "" {
			return result
		}
	}
	return ""
}

func phpIncludeSource(path string) basetypes.ModuleClass {
	if strings.HasPrefix(path, ".") || strings.HasPrefix(path, "/") {
		return basetypes.ModuleLocalProject
	}
	return basetypes.ModuleUnknown
}
