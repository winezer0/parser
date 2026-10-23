package syntax

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// Annotation describes one declaration annotation and its source location.
type Annotation struct {
	Name string
	Args string
	Line int
}

// Annotations returns annotations in declaration source order.
func Annotations(decl *sitter.Node, src []byte) []Annotation {
	if decl == nil {
		return nil
	}
	var out []Annotation
	for i := 0; i < int(decl.NamedChildCount()); i++ {
		modifiers := decl.NamedChild(i)
		if modifiers == nil || modifiers.Type() != "modifiers" {
			continue
		}
		for j := 0; j < int(modifiers.NamedChildCount()); j++ {
			if annotation, ok := readAnnotation(modifiers.NamedChild(j), src); ok {
				out = append(out, annotation)
			}
		}
	}
	return out
}

// readAnnotation decodes one annotation without interpreting framework semantics.
func readAnnotation(node *sitter.Node, src []byte) (Annotation, bool) {
	if node == nil || (node.Type() != "marker_annotation" && node.Type() != "annotation") {
		return Annotation{}, false
	}
	name := node.ChildByFieldName("name")
	if name == nil {
		return Annotation{}, false
	}
	annotation := Annotation{Name: name.Content(src), Line: basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row)}
	if args := node.ChildByFieldName("arguments"); args != nil {
		text := args.Content(src)
		if strings.HasPrefix(text, "(") && strings.HasSuffix(text, ")") {
			text = text[1 : len(text)-1]
		}
		annotation.Args = text
	}
	return annotation, true
}
