package php

import (
	"bytes"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// phpDocParam represents a single @param annotation.
type phpDocParam struct {
	name string
	typ  string
}

// phpDocInfo stores parsed PHPDoc data.
type phpDocInfo struct {
	params     []phpDocParam
	returnType string
	varType    string
}

// parsePHPDoc parses a PHPDoc comment block and extracts type information from @param/@return/@var.
func parsePHPDoc(doc string) phpDocInfo {
	var info phpDocInfo
	lines := strings.Split(doc, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "@") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "@param":
			if len(fields) >= 3 {
				info.params = append(info.params, phpDocParam{
					typ:  fields[1],
					name: strings.TrimPrefix(fields[2], "$"),
				})
			}
		case "@return":
			info.returnType = fields[1]
		case "@var":
			info.varType = fields[1]
		}
	}
	return info
}

// extractPHPDocAbove extracts the full PHPDoc comment above a node, including all annotation lines.
// Unlike langutils.ExtractDocAbove, it preserves lines such as @param, @return, and @var.
func extractPHPDocAbove(src []byte, startRow0 int) string {
	if startRow0 <= 0 || len(src) == 0 {
		return ""
	}
	end := -1
	row := 0
	for i := 0; i < len(src); i++ {
		if src[i] != '\n' {
			continue
		}
		row++
		end = i
		if row == startRow0 {
			break
		}
	}
	if end < 0 {
		return ""
	}

	blockEnd := []byte("*/")
	blockStart := []byte("/**")

	collected := make([]string, 0, 8)
	inBlock := false
	for end >= 0 {
		prev := bytes.LastIndexByte(src[:end], '\n')
		line := bytes.TrimRight(src[prev+1:end], "\r")
		trimmed := bytes.TrimSpace(line)
		end = prev

		if !inBlock && bytes.HasSuffix(trimmed, blockEnd) {
			body := bytes.TrimSuffix(trimmed, blockEnd)
			body = bytes.TrimSpace(body)
			if bytes.HasPrefix(trimmed, blockStart) {
				inner := bytes.TrimPrefix(body, blockStart)
				inner = bytes.TrimSpace(inner)
				if len(inner) != 0 {
					collected = append(collected, string(inner))
				}
				goto done
			}
			inBlock = true
			if len(body) != 0 {
				collected = append(collected, langutils.StripBlockStarLineBytes(body))
			}
			continue
		}
		if inBlock {
			if bytes.HasPrefix(trimmed, blockStart) {
				body := bytes.TrimPrefix(trimmed, blockStart)
				body = bytes.TrimSpace(body)
				if len(body) != 0 {
					collected = append(collected, langutils.StripBlockStarLineBytes(body))
				}
				goto done
			}
			collected = append(collected, langutils.StripBlockStarLineBytes(trimmed))
			continue
		}
		if len(trimmed) == 0 {
			if len(collected) == 0 {
				continue
			}
			goto done
		}
		if len(collected) == 0 && langutils.IsDocWrapperLine(trimmed) {
			continue
		}
		goto done
	}

done:
	if len(collected) == 0 {
		return ""
	}
	for i, j := 0, len(collected)-1; i < j; i, j = i+1, j-1 {
		collected[i], collected[j] = collected[j], collected[i]
	}
	return strings.Join(collected, "\n")
}

// emitPHPDocCallableTypeEdges extracts parameter and return types for functions and methods from PHPDoc and generates TypedAs/References edges.
func (h *PhpHandler) emitPHPDocCallableTypeEdges(node *sitter.Node, src []byte, filePath string, ownerID string, result *basetypes.ExtractionResult) {
	startLine := int(node.StartPoint().Row)
	doc := extractPHPDocAbove(src, startLine)
	if doc == "" {
		return
	}
	pinfo := parsePHPDoc(doc)
	line := startLine + 1
	for _, p := range pinfo.params {
		if p.typ == "" {
			continue
		}
		toNode := basetypes.ToNode{Name: p.typ, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
		edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeTypedAs, filePath, line)
		result.AddEdge(edge)
	}
	if pinfo.returnType != "" {
		toNode := basetypes.ToNode{Name: pinfo.returnType, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
		edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeReferences, filePath, line)
		result.AddEdge(edge)
	}
}

// emitPHPDocPropertyTypeEdge extracts property types from PHPDoc @var and generates TypedAs edges.
func (h *PhpHandler) emitPHPDocPropertyTypeEdge(node *sitter.Node, src []byte, filePath string, ownerID string, result *basetypes.ExtractionResult) {
	startLine := int(node.StartPoint().Row)
	doc := extractPHPDocAbove(src, startLine)
	if doc == "" {
		return
	}
	pinfo := parsePHPDoc(doc)
	if pinfo.varType != "" {
		toNode := basetypes.ToNode{Name: pinfo.varType, Language: basetypes.LanguagePHP, NodeKind: basetypes.KindType, IsResolved: false}
		edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeTypedAs, filePath, startLine+1)
		result.AddEdge(edge)
	}
}
