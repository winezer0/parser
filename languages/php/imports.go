package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/importclassification"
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
	displayName := importedName
	if alias != "" {
		displayName = alias
	}
	meta := importclassification.ApplyMeta(map[string]any{basetypes.MetaPath: fullPath, basetypes.MetaImportType: importType}, importSource)
	importNode := em.Node(tsemitter.NodeSpec{
		Kind: basetypes.KindImport, Name: displayName, FilePath: em.FilePath,
		StartLine: line, EndLine: line, Language: basetypes.LanguagePHP, Meta: meta,
	})
	em.Result.AddNode(importNode)
	toNode := basetypes.ToNode{ID: importNode.ID, IsResolved: true}
	edge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: toNode, Kind: basetypes.EdgeContains, Line: line})
	em.Result.AddEdge(edge)
	importToNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: fullPath, Name: importedName, ImportType: importType, Language: basetypes.LanguagePHP, IsResolved: false, Alias: alias}
	importEdge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: importToNode, Kind: basetypes.EdgeImports, Line: line, SourceNode: sourceNode, Classification: basetypes.ImportTargetClassification(importSource), Alias: alias})

	localName := alias
	if localName == "" {
		localName = importedName
	}
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: fullPath, ImportPath: fullPath, LocalName: localName, ImportedName: importedName,
		UnitHint:  em.ImportCodeUnitHint(basetypes.LanguagePHP, fullPath, importedName, basetypes.ImportBindingKindNamed),
		StartLine: line, BindingKind: basetypes.ImportBindingKindNamed,
		ResolutionSource: basetypes.ImportBindingSourceParserHeuristic,
		Origin:           basetypes.OriginASTResolved,
	})
	em.Result.AddEdge(importEdge)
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
	path := phpExtractStringContent(node, src)
	if path == "" {
		return
	}
	rawPath := path
	line := int(node.StartPoint().Row) + 1
	importSource := phpIncludeSource(path)
	path, importSource = em.ApplyImportContext(path, importSource)
	importNode := em.Node(tsemitter.NodeSpec{
		Kind: basetypes.KindImport, Name: path, FilePath: em.FilePath,
		StartLine: line, EndLine: line, Language: basetypes.LanguagePHP,
		Meta: importclassification.ApplyMeta(map[string]any{basetypes.MetaPath: path}, importSource),
	})
	em.Result.AddNode(importNode)
	toNode := basetypes.ToNode{ID: importNode.ID, IsResolved: true}
	edge := em.Edge(tsemitter.EdgeSpec{From: em.FileID, To: toNode, Kind: basetypes.EdgeContains, Line: line})
	em.Result.AddEdge(edge)
	importsEdge := em.Edge(tsemitter.EdgeSpec{
		// TODO: replace the hardcoded "include" string.
		From: em.FileID, To: basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: path, Name: basetypes.LanguagePHP, ImportType: "include", IsResolved: true},
		Kind: basetypes.EdgeImports, SourceFile: em.FilePath, Line: line, SourceNode: node, Classification: basetypes.ImportTargetClassification(importSource)})

	em.Result.AddEdge(importsEdge)
	em.Result.AddImportBindingFact(basetypes.ImportBindingFact{
		RawImportPath: rawPath, ImportPath: path, StartLine: line,
		UnitHint: em.ImportCodeUnitHint(basetypes.LanguagePHP, path, "", basetypes.ImportBindingKindInclude),
		StartCol: int(node.StartPoint().Column), BindingKind: basetypes.ImportBindingKindInclude,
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
