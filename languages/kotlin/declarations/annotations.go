package declarations

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/kotlin/syntax"
	"github.com/winezer0/parser/languages/langutils/annotations"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// EmitAnnotations emits annotations attached to one Kotlin declaration.
func EmitAnnotations(node *sitter.Node, fromID string, src []byte, em *tsemitter.NodeEmitter, annotationSeen map[string]bool) {
	for _, ann := range kotlinCollectAnnotations(node, src) {
		annotations.EmitAnnotationEdge(fromID, basetypes.LanguageKotlin, ann.name, ann.args, ann.line, em, annotationSeen)
	}
}

type kotlinAnnotation struct {
	name string
	args string
	line int
}

// kotlinCollectAnnotations collects modifier annotations without inspecting nested declarations.
func kotlinCollectAnnotations(node *sitter.Node, src []byte) []kotlinAnnotation {
	if node == nil {
		return nil
	}
	modifiers := syntax.Child(node, "modifiers")
	if modifiers == nil {
		return nil
	}
	var anns []kotlinAnnotation
	for index := 0; index < int(modifiers.ChildCount()); index++ {
		child := modifiers.Child(index)
		if child == nil || child.Type() != "annotation" {
			continue
		}
		text := strings.TrimSpace(child.Content(src))
		text = strings.TrimPrefix(text, "@")
		name := text
		args := ""
		if idx := strings.Index(text, "("); idx >= 0 {
			name = strings.TrimSpace(text[:idx])
			args = strings.TrimSpace(strings.TrimSuffix(text[idx+1:], ")"))
		}
		if idx := strings.LastIndex(name, "."); idx >= 0 {
			name = name[idx+1:]
		}
		if name == "" {
			continue
		}
		anns = append(anns, kotlinAnnotation{name: name, args: args, line: basetypes.SourceLineFromTreeSitterRow(child.StartPoint().Row)})
	}
	return anns
}
