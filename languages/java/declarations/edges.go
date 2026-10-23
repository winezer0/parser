package declarations

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/languages/langutils/annotations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitJavaAnnotationEdges emits annotation edges
func (ctx *Context) emitJavaAnnotationEdges(annotationList []javasyntax.Annotation, ownerID string) {
	em := ctx.Emitter
	seen := ctx.AnnotationSeen
	for _, ann := range annotationList {
		edgeID := ownerID + "::ann::" + ann.Name
		if seen[edgeID] {
			continue
		}
		seen[edgeID] = true
		annotations.EmitAnnotationEdge(ownerID, basetypes.LanguageJava, ann.Name, ann.Args, ann.Line, em, seen)
	}
}

// emitJavaThrowsEdges emits throws edges
func (ctx *Context) emitJavaThrowsEdges(methodNode *sitter.Node, fromID string, line int) {
	em := ctx.Emitter
	src := ctx.Source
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
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
				From: fromID, To: toNode, Kind: basetypes.EdgeThrows, Line: line, Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved},
			}))
		}
	}
}
