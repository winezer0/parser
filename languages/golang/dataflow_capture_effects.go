package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// capturedCallEffects retains actual invoked closure captures through lexical object bindings.
func (w *goFlowWalker) capturedCallEffects(call *sitter.Node, closure string) ([]goMutableArgument, []string) {
	var outputs []goMutableArgument
	var inputs []string
	for _, edge := range w.em.Result.Edges {
		if edge.Kind != basetypes.EdgeCaptures || edge.From != closure {
			continue
		}
		name, _ := edge.Meta[basetypes.MetaName].(string)
		values := w.scope.bindings[name]
		inputs = append(inputs, values...)
		for _, id := range values {
			object, ok := w.objects[id]
			if ok && object.reference {
				outputs = append(outputs, goMutableArgument{node: call, object: object, captured: true})
			}
		}
	}
	return outputs, inputs
}
