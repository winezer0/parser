package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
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

func (h *PhpHandler) emitPHPImport(filePath string, fileNode *basetypes.Node, result *basetypes.ExtractionResult, line int, fullPath, importedName, alias, importType string) {
	displayName := importedName
	if alias != "" {
		displayName = alias
	}
	importID := basetypes.ToNode{
		FilePath:   filePath,
		Name:       displayName,
		NodeKind:   basetypes.KindImport,
		StartLine:  line,
		StartCol:   0,
		PkgName:    "",
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()
	meta := map[string]any{basetypes.MetaPath: fullPath, basetypes.MetaIsExternal: true, basetypes.MetaImportType: importType}
	if alias != "" {
		meta["alias"] = alias
	}
	importNode := &basetypes.Node{
		ID: importID, Kind: basetypes.KindImport, Name: displayName, FilePath: filePath,
		StartLine: line, EndLine: line, Language: basetypes.LanguagePHP, Meta: meta,
	}
	result.AddNode(importNode)
	toNode := basetypes.ToNode{ID: importID, IsResolved: true}
	edge := basetypes.MakeEdge(fileNode.ID, toNode, basetypes.EdgeContains, filePath, line)
	result.AddEdge(edge)
	importToNode := basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: fullPath, Name: importedName, ImportType: importType, Language: basetypes.LanguagePHP, IsResolved: false, Alias: alias}
	importEdge := basetypes.MakeEdge(fileNode.ID, importToNode, basetypes.EdgeImports, filePath, line)
	importEdge.Alias = alias
	result.AddEdge(importEdge)
}

func (h *PhpHandler) extractUseImport(node *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	importType := phpUseImportType(node, src)
	line := int(node.StartPoint().Row) + 1
	groupClauses := phpGroupUseClauses(node, src)
	if len(groupClauses) > 0 {
		for _, clause := range groupClauses {
			fullPath, importedName, alias := phpUseImportPartsFromText(clause)
			h.emitPHPImport(em.FilePath, em.Result.Nodes[0], em.Result, line, fullPath, importedName, alias, importType)
		}
		return
	}
	fullPath, importedName, alias := phpUseImportParts(node, src)
	if fullPath == "" {
		return
	}
	h.emitPHPImport(em.FilePath, em.Result.Nodes[0], em.Result, line, fullPath, importedName, alias, importType)
}

func phpUseImportPartsFromText(text string) (string, string, string) {
	alias := ""
	if idx := strings.LastIndex(text, " as "); idx >= 0 {
		alias = strings.TrimSpace(text[idx+4:])
		text = strings.TrimSpace(text[:idx])
	}
	fullPath := strings.TrimSpace(text)
	importedName := fullPath
	if idx := strings.LastIndex(importedName, "\\"); idx >= 0 {
		importedName = importedName[idx+1:]
	}
	return fullPath, importedName, alias
}

func (h *PhpHandler) extractRequireInclude(node *sitter.Node, src []byte, em *basetypes.NodeEmitter) {
	path := phpExtractStringContent(node, src)
	if path == "" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	importID := basetypes.ToNode{
		FilePath:   em.FilePath,
		Name:       path,
		NodeKind:   basetypes.KindImport,
		StartLine:  line,
		StartCol:   0,
		PkgName:    em.PkgName,
		TypeName:   "",
		ArgCount:   nil,
		IsResolved: true,
	}.ToNodeID()
	importNode := &basetypes.Node{
		ID: importID, Kind: basetypes.KindImport, Name: path,
		FilePath: em.FilePath, StartLine: line, EndLine: line, Language: basetypes.LanguagePHP,
		Meta: map[string]any{basetypes.MetaPath: path, basetypes.MetaIsExternal: !strings.HasPrefix(path, ".")},
	}
	em.AddNodeObj(importNode)
	toNode := basetypes.ToNode{ID: importID, IsResolved: true}
	edge := basetypes.MakeEdge(em.FileID, toNode, basetypes.EdgeContains, em.FilePath, line)
	em.AddEdgeObj(edge)
	importsEdge := &basetypes.Edge{
		//TODO "include" 字符串硬编码修改
		From: em.FileID, To: basetypes.ToNode{NodeKind: basetypes.KindImport, PkgName: path, Name: basetypes.LanguagePHP, ImportType: "include", IsResolved: true}.ToNodeID(),
		Kind: basetypes.EdgeImports, SourceFile: em.FilePath, Line: line,
	}
	em.AddEdgeObj(importsEdge)
}

// phpExtractStringContent 从 AST 节点中递归查找第一个 string_content 节点并返回其文本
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
