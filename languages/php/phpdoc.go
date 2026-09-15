package php

import (
	"bytes"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/declare"
	"github.com/winezer0/parser/languages/langutils/docs"
	"github.com/winezer0/parser/tsemitter"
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
				collected = append(collected, docs.StripBlockStarLineBytes(body))
			}
			continue
		}
		if inBlock {
			if bytes.HasPrefix(trimmed, blockStart) {
				body := bytes.TrimPrefix(trimmed, blockStart)
				body = bytes.TrimSpace(body)
				if len(body) != 0 {
					collected = append(collected, docs.StripBlockStarLineBytes(body))
				}
				goto done
			}
			collected = append(collected, docs.StripBlockStarLineBytes(trimmed))
			continue
		}
		if len(trimmed) == 0 {
			if len(collected) == 0 {
				continue
			}
			goto done
		}
		if len(collected) == 0 && docs.IsDocWrapperLine(trimmed) {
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

// emitPHPDocCallableTypeEdges fills declaration types that have no AST annotation.
func (h *PhpHandler) emitPHPDocCallableTypeEdges(node *sitter.Node, src []byte, ownerID string, em *tsemitter.NodeEmitter) {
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
		paramID := phpCallableParamID(em.Result, ownerID, p.name)
		if paramID == "" || phpHasDeclaredTypeEdge(em.Result, paramID, basetypes.EdgeTypedAs) {
			continue
		}
		ref := phpDeclaredTypeRef(p.typ, basetypes.TypeEvidenceAnnotated, basetypes.TypeEvidenceSourceDocAnnotation)
		declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{
			From: paramID, Kind: basetypes.EdgeTypedAs,
			Ref:  ref,
			Line: line, Origin: basetypes.OriginASTInferred,
		})
		emitPHPCompositeTypeReferences(paramID, ref, em, line)
	}
	if pinfo.returnType != "" && !phpHasDeclaredTypeEdge(em.Result, ownerID, basetypes.EdgeReturns) {
		position := 0
		ref := phpDeclaredTypeRef(pinfo.returnType, basetypes.TypeEvidenceAnnotated, basetypes.TypeEvidenceSourceDocAnnotation)
		declare.MustEmitDeclaredTypeEdge(em, declare.DeclaredTypeEdgeSpec{
			From: ownerID, Kind: basetypes.EdgeReturns,
			Ref:  ref,
			Line: line, ReturnPosition: &position, Origin: basetypes.OriginASTInferred,
		})
		emitPHPCompositeTypeReferences(ownerID, ref, em, line)
	}
}

func phpCallableParamID(result *basetypes.ExtractionResult, ownerID, name string) string {
	if result == nil || ownerID == "" || name == "" {
		return ""
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeParamOf || edge.To != ownerID {
			continue
		}
		param := basetypes.ToNodeFromID(edge.From)
		if param.NodeKind == basetypes.KindParam && param.Name == name {
			return edge.From
		}
	}
	return ""
}

func phpHasDeclaredTypeEdge(result *basetypes.ExtractionResult, from string, kind basetypes.EdgeKind) bool {
	if result == nil {
		return false
	}
	for _, edge := range result.Edges {
		if edge != nil && edge.From == from && edge.Kind == kind {
			return true
		}
	}
	wantRole := basetypes.TypeCandidateValue
	if kind == basetypes.EdgeReturns {
		wantRole = basetypes.TypeCandidateReturn
	}
	for _, node := range result.Nodes {
		if node == nil || node.ID != from {
			continue
		}
		if kind == basetypes.EdgeTypedAs && node.Kind == basetypes.KindParam {
			wantRole = basetypes.TypeCandidateParameter
		}
		slots, _ := node.Meta[basetypes.MetaTypeSlots].([]basetypes.TypeSlotFact)
		for _, slot := range slots {
			if slot.Role == wantRole && slot.Evidence.Level == basetypes.TypeEvidenceDeclared {
				return true
			}
		}
	}
	return false
}
