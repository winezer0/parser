package php

import (
	"bytes"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

// phpDocParam 表示单个 @param 注解
type phpDocParam struct {
	name string
	typ  string
}

// phpDocInfo 保存解析后的 PHPDoc 数据
type phpDocInfo struct {
	params     []phpDocParam
	returnType string
	varType    string
}

// parsePHPDoc 解析 PHPDoc 注释块，提取 @param/@return/@var 的类型信息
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

// extractPHPDocAbove 提取节点上方的完整 PHPDoc 注释（包含所有注解行），
// 与 langutils.ExtractDocAbove 不同，它保留 @param/@return/@var 等行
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

// emitPHPDocCallableTypeEdges 从 PHPDoc 中提取函数/方法的参数和返回类型，生成 TypedAs/References 边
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

// emitPHPDocPropertyTypeEdge 从 PHPDoc @var 中提取属性类型，生成 TypedAs 边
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
