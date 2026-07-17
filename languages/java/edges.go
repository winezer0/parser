package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// javaAnnotation 存储注解信息
type javaAnnotation struct {
	name string
	args string
	line int
}

// javaCollectAnnotations 收集声明上的所有注解
func javaCollectAnnotations(decl *sitter.Node, src []byte) []javaAnnotation {
	if decl == nil {
		return nil
	}
	var out []javaAnnotation
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		c := decl.NamedChild(i)
		if c == nil || c.Type() != "modifiers" {
			continue
		}
		for j := 0; j < int(c.NamedChildCount()); j++ {
			m := c.NamedChild(j)
			if m == nil {
				continue
			}
			if m.Type() != "marker_annotation" && m.Type() != "annotation" {
				continue
			}
			nameNode := m.ChildByFieldName("name")
			if nameNode == nil {
				continue
			}
			ann := javaAnnotation{
				name: nameNode.Content(src),
				line: int(m.StartPoint().Row) + 1,
			}
			if argNode := m.ChildByFieldName("arguments"); argNode != nil {
				txt := argNode.Content(src)
				if len(txt) >= 2 && txt[0] == '(' && txt[len(txt)-1] == ')' {
					txt = txt[1 : len(txt)-1]
				}
				ann.args = txt
			}
			out = append(out, ann)
		}
	}
	return out
}

// emitJavaAnnotationEdges 发射注解边
func (h *JavaHandler) emitJavaAnnotationEdges(annotations []javaAnnotation, ownerID, filePath string, result *basetypes.ExtractionResult, seen map[string]bool) {
	for _, ann := range annotations {
		edgeID := ownerID + "::ann::" + ann.name
		if seen[edgeID] {
			continue
		}
		seen[edgeID] = true
		// 注解边（使用 ToNode）
		toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: ann.name, Language: basetypes.LanguageJava, IsResolved: false}
		edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeAnnotated, filePath, ann.line)
		edge.Source = basetypes.SourceUnknown
		result.AddEdge(edge)
	}
}

// emitJavaThrowsEdges 发射 throws 边
func (h *JavaHandler) emitJavaThrowsEdges(methodNode *sitter.Node, src []byte, fromID, filePath string, line int, result *basetypes.ExtractionResult) {
	if methodNode == nil {
		return
	}
	for i := 0; i < int(methodNode.ChildCount()); i++ {
		c := methodNode.Child(i)
		if c == nil || c.Type() != "throws" {
			continue
		}
		for j := 0; j < int(c.ChildCount()); j++ {
			t := c.Child(j)
			if t == nil {
				continue
			}
			tt := t.Type()
			if tt != "type_identifier" && tt != "scoped_type_identifier" && tt != "generic_type" {
				continue
			}
			exceptionType := strings.TrimSpace(t.Content(src))
			if exceptionType == "" {
				continue
			}
			// throws 边（使用 ToNode）
			toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: exceptionType, Language: basetypes.LanguageJava, IsResolved: false}
			edge := basetypes.MakeEdge(fromID, toNode, basetypes.EdgeThrows, filePath, line)
			edge.Source = basetypes.SourceUnknown
			result.AddEdge(edge)
		}
	}
}
