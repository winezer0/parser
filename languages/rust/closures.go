package rust

import (
	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/modelutils/callsyntax"
	"github.com/winezer0/parser/tsemitter"
	"github.com/winezer0/parser/tsitter"
)

// rustCallableBodies maps graph declarations to exact syntax starts and adds nested closures.
func rustCallableBodies(em *tsemitter.NodeEmitter, source []byte) *functions.FunctionBodyIndex {
	index := &functions.FunctionBodyIndex{ByID: make(map[string]functions.FunctionBody)}
	graph := make(map[basetypes.LexicalPosition]string)
	for _, node := range em.Result.Nodes {
		if node.Kind == basetypes.KindFunction || node.Kind == basetypes.KindMethod {
			graph[basetypes.LexicalPosition{Line: node.StartLine, Column: node.StartCol}] = node.ID
		}
	}
	var walk func(*tsitter.Node, string)
	walk = func(node *tsitter.Node, owner string) {
		if node == nil {
			return
		}
		if node.Type() == "function_item" || node.Type() == "function_signature_item" {
			owner = graph[rustPosition(node)]
		}
		if (node.Type() == "closure_expression" || node.Type() == callsyntax.RustAsyncBlock) && owner != "" {
			at, end := rustPosition(node), node.EndPoint()
			closure := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true, Kind: basetypes.KindClosure, Name: langnaming.MakeClosureName(at.Line), StartLine: at.Line, StartCol: at.Column, EndLine: basetypes.SourceLineFromTreeSitterRow(end.Row), EndCol: basetypes.SourceColumnFromTreeSitterColumn(end.Column), Language: basetypes.LanguageRust, Meta: map[string]any{basetypes.MetaIsClosure: true}})
			em.Result.AddNode(closure)
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: closure.ID, To: basetypes.ToNode{ID: owner, IsResolved: true}, Kind: basetypes.EdgeMemberOf, Line: at.Line, Origin: basetypes.OriginASTResolved}))
			owner = closure.ID
			(&RustHandler{}).emitRustFunctionShapeSubGraph(owner, node, source, em, at.Line)
		}
		recordedBody := false
		if owner != "" && (node.Type() == "function_item" || node.Type() == "closure_expression" || node.Type() == callsyntax.RustAsyncBlock) {
			if body := callsyntax.RustCallableBody(node); body != nil {
				index.ByID[owner] = functions.FunctionBody{Declaration: node, Body: body, StartLine: rustPosition(node).Line}
				recordedBody = true
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			walk(node.NamedChild(i), owner)
		}
		// Publish delayed-body results before an enclosing await consumes them.
		if recordedBody {
			index.Order = append(index.Order, owner)
		}
	}
	walk(em.Root, "")
	return index
}

// emitRustCaptures uses exact selected value declarations owned outside each closure.
func emitRustCaptures(context rustExpressionContext, index *functions.FunctionBodyIndex, em *tsemitter.NodeEmitter) {
	for _, owner := range index.Order {
		entry := index.ByID[owner]
		if entry.Declaration.Type() != "closure_expression" && entry.Declaration.Type() != callsyntax.RustAsyncBlock {
			continue
		}
		seen := make(map[string]bool)
		walkRustNodes(entry.Body, func(node *tsitter.Node) bool {
			if node.Type() == "function_item" || node.Type() == "closure_expression" || node.Type() == callsyntax.RustAsyncBlock {
				return false
			}
			if node.Type() != "identifier" || !rustValueReference(node) {
				return true
			}
			lookup := context.lookup(node.Content(context.source), "", node)
			if lookup.State != basetypes.LexicalBound || (lookup.Binding.Kind != basetypes.LexicalParameter && lookup.Binding.Kind != basetypes.LexicalVariable) {
				return true
			}
			declaration := context.sites[lookup.Binding.Declaration]
			if declaration == nil || declaration.StartByte() >= entry.Declaration.StartByte() {
				return true
			}
			target := context.graphDeclaration(lookup.Binding)
			if target == "" || seen[target] {
				return true
			}
			seen[target] = true
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: owner, To: basetypes.ToNode{ID: target, IsResolved: true}, Kind: basetypes.EdgeCaptures, SourceNode: node, Line: rustPosition(node).Line}))
			return true
		})
	}
}

// rustValueReference excludes declaration patterns, item paths, labels, and member labels.
func rustValueReference(node *tsitter.Node) bool {
	for child, parent := node, node.Parent(); parent != nil; child, parent = parent, parent.Parent() {
		switch parent.Type() {
		case "scoped_identifier", "scoped_type_identifier", "label", "type_arguments", "parameter", "type_parameter":
			return false
		case "let_declaration":
			pattern := parent.ChildByFieldName("pattern")
			return pattern == nil || !pattern.Equal(child)
		case "field_initializer":
			field := parent.ChildByFieldName("field")
			return field == nil || !field.Equal(child)
		case "call_expression", "expression_statement", "block", "return_expression", "binary_expression", "field_expression":
			return true
		}
	}
	return false
}
