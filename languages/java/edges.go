package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// javaAnnotation stores annotation information
type javaAnnotation struct {
	name string
	args string
	line int
}

// javaCollectAnnotations collects all annotations on a declaration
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

// emitJavaAnnotationEdges emits annotation edges
func (h *JavaHandler) emitJavaAnnotationEdges(annotations []javaAnnotation, ownerID string, em *tsemitter.NodeEmitter, seen map[string]bool) {
	for _, ann := range annotations {
		edgeID := ownerID + "::ann::" + ann.name
		if seen[edgeID] {
			continue
		}
		seen[edgeID] = true
		langutils.EmitAnnotationEdge(ownerID, basetypes.LanguageJava, ann.name, ann.args, ann.line, em, seen)
	}
}

// emitJavaThrowsEdges emits throws edges
func (h *JavaHandler) emitJavaThrowsEdges(methodNode *sitter.Node, src []byte, fromID, filePath string, line int, result *basetypes.ExtractionResult) {
	em := tsemitter.NewNodeEmitter(nil, filePath, "", basetypes.LanguageJava, result)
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
			// throws edge (using ToNode)
			toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: exceptionType, Language: basetypes.LanguageJava, IsResolved: false}
			edge := em.Edge(tsemitter.EdgeSpec{From: fromID, To: toNode, Kind: basetypes.EdgeThrows, Line: line})
			edge.ResolutionState = basetypes.ResolutionUnresolved
			result.AddEdge(edge)
		}
	}
}
