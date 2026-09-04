package langutils

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

// annotationArgsMaxLen limits the length of annotation parameter metadata to avoid large response expansion.
const annotationArgsMaxLen = 200

// AnnotationNodeIDWithContext Returns the canonical annotation node ID with ParserContext.
func AnnotationNodeIDWithContext(lang, name string, pc *basetypes.ParserContext) string {
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{
			NodeKind:   basetypes.KindType,
			Name:       name,
			Language:   lang,
			QualName:   "annotation",
			IsResolved: true,
		},
		pc,
	)
}

// EmitAnnotationEdge Appends the synthetic annotation node and fromID to the annotated edge of the annotation node.
func EmitAnnotationEdge(
	fromID, lang, name, args string,
	line int,
	em *tsemitter.NodeEmitter,
	seen map[string]bool,
) {
	if name == "" || fromID == "" || em == nil || em.Result == nil {
		return
	}
	if seen == nil {
		seen = make(map[string]bool)
	}
	annoID := AnnotationNodeIDWithContext(lang, name, em.Context)
	if !seen[annoID] {
		seen[annoID] = true
		node := &basetypes.Node{
			ID:        annoID,
			Kind:      basetypes.KindType,
			Name:      name,
			FilePath:  em.FilePath,
			StartLine: line,
			EndLine:   line,
			Language:  lang,
			Meta: map[string]any{
				basetypes.MetaKind:      basetypes.SubKindAnnotation,
				basetypes.MetaSynthetic: true,
			},
		}
		em.Result.AddNode(em.PrepareNode(node))
	}
	var edgeMeta map[string]any
	if trimmed := truncateAnnotationArgs(args); trimmed != "" {
		edgeMeta = map[string]any{basetypes.MetaArgs: trimmed}
	}
	edge := em.Edge(tsemitter.EdgeSpec{
		From:       fromID,
		To:         basetypes.ToNode{ID: annoID, IsResolved: true},
		Kind:       basetypes.EdgeAnnotated,
		SourceFile: em.FilePath,
		Line:       line,
		Meta:       edgeMeta,
	})
	edge.Origin = basetypes.OriginASTResolved
	em.Result.AddEdge(em.PrepareEdge(edge))
	basetypes.CanonicalizeKnownNodeEndpoints(em.Result)
}

func truncateAnnotationArgs(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if len(s) <= annotationArgsMaxLen {
		return s
	}
	cut := annotationArgsMaxLen
	for cut > 0 && (s[cut]&0xC0) == 0x80 {
		cut--
	}
	return s[:cut] + "..."
}

// ExtractParenArgs Returns the substring between the outermost balancing brackets.
func ExtractParenArgs(s string) string {
	open := strings.IndexByte(s, '(')
	if open < 0 {
		return ""
	}
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return s[open+1 : i]
			}
		}
	}
	return ""
}
