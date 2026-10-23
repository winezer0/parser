package lexical

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// typeParameters records generic name occupancy without interpreting type constraints as declarations.
func (b *builder) typeParameters(node *tsitter.Node, env environment) {
	list := child(node, "type_parameters")
	if list == nil {
		return
	}
	for i := 0; i < int(list.NamedChildCount()); i++ {
		parameter := list.NamedChild(i)
		if parameter.Type() == "type_parameter" {
			b.bind(child(parameter, "type_identifier"), env, basetypes.LexicalType, position(node, false))
		}
	}
}
