package lexical

import (
	"github.com/winezer0/parser/basetypes"
	shared "github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/tsitter"
)

type pendingWrite struct {
	node  *tsitter.Node
	scope int
}

// finishWrites selects declarations only after all declaration spaces are known.
func (b *builder) finishWrites() {
	for _, write := range b.writes {
		b.applyWrite(write)
	}
}

// applyWrite records initialization without executing a nested callable in its parent.
func (b *builder) applyWrite(write pendingWrite) {
	name := write.node.ChildByFieldName("left")
	if name == nil || name.Type() != "identifier" {
		return
	}
	deferred := false
	for scope := write.scope; scope != 0; scope = b.Snapshot.Scopes[scope-1].ParentID {
		if index, exists := b.Binding(scope, b.text(name)); exists {
			b.writeEvent(write, index, deferred)
			return
		}
		deferred = deferred || b.Snapshot.Scopes[scope-1].Kind == basetypes.LexicalFunction
	}
}

// writeEvent keeps uncertain branches and invalid predeclaration writes conservative.
func (b *builder) writeEvent(write pendingWrite, index int, deferred bool) {
	fact := b.Snapshot.Bindings[index]
	if fact.Kind != basetypes.LexicalVariable && fact.Kind != basetypes.LexicalParameter {
		return
	}
	state := basetypes.LexicalBound
	if deferred || conditionalWrite(write.node) || shared.Before(position(write.node, false), fact.Declaration) || b.text(write.node.ChildByFieldName("operator")) != "=" {
		state = basetypes.LexicalUnknown
	}
	event := basetypes.LexicalBindingEvent{At: position(write.node, true), State: state}
	if value := write.node.ChildByFieldName(csharpCallableValueField); state == basetypes.LexicalBound && value != nil && value.Type() == csharpCallableLiteral {
		event.CallableDeclaration = position(value, false)
	}
	b.AddEvent(index, event)
}

const csharpCallableValueField = "right"

// conditionalWrite detects paths whose execution cannot initialize a later join.
func conditionalWrite(node *tsitter.Node) bool {
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		switch parent.Type() {
		case "method_declaration", "constructor_declaration", "local_function_statement", "lambda_expression", "anonymous_method_expression":
			return false
		case "if_statement", "while_statement", "do_statement", "for_statement", "foreach_statement", "try_statement", "conditional_expression", "binary_expression":
			return true
		}
	}
	return false
}
