package cpp

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	cpplexical "github.com/winezer0/parser/languages/cpp/lexical"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// cppClassProjection shares the owning class identity across member emitters.
type cppClassProjection struct {
	source   []byte
	em       *tsemitter.NodeEmitter
	name, id string
}

// cppSourcePath derives a declaration's canonical namespace/class path from its owning syntax.
func cppSourcePath(node *sitter.Node, source []byte) string {
	var parts []string
	for current := node; current != nil; current = current.Parent() {
		switch current.Type() {
		case "namespace_definition", "class_specifier", "struct_specifier", "union_specifier":
			if name := current.ChildByFieldName("name"); name != nil {
				parts = append([]string{name.Content(source)}, parts...)
			}
		}
	}
	return strings.Join(parts, "::")
}

// cppDeclarationIdentity stamps the exact source name used by lexical facts.
func cppDeclarationIdentity(meta map[string]any, token *sitter.Node) basetypes.LexicalPosition {
	at := cpplexical.Position(token)
	meta[basetypes.MetaLexicalDeclaration] = fmt.Sprintf("%d:%d", at.Line, at.Column)
	return at
}
