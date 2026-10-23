package lexical

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsitter"
)

// outVariable handles guaranteed direct calls and diagnoses conditional declaration paths.
func (b *builder) outVariable(node *tsitter.Node, scope int) {
	argument := node.Parent()
	if argument == nil || argument.Type() != "argument" || !strings.HasPrefix(strings.TrimSpace(b.text(argument)), "out ") {
		b.Incomplete("unsupported C# deconstruction declaration")
		return
	}
	arguments := argument.Parent()
	if arguments == nil || arguments.Parent() == nil {
		b.Incomplete("missing C# out invocation")
		return
	}
	call := arguments.Parent()
	parent := call.Parent()
	if call.Type() != "invocation_expression" || parent == nil || (parent.Type() != "expression_statement" && parent.Type() != "variable_declarator") {
		b.Incomplete("unsupported C# conditional out declaration")
		return
	}
	typeName := b.text(node.ChildByFieldName("type"))
	if typeName == "var" {
		typeName = ""
	}
	b.bind(node.ChildByFieldName("name"), scope, bindingSpec{kind: basetypes.LexicalVariable, typeName: typeName, initializer: call})
}
