package golang

import (
	"fmt"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/modelutils/lexical"
	"github.com/winezer0/parser/modelutils/valueflow"
	sitter "github.com/winezer0/parser/tsitter"
)

type goReturnedField struct {
	path string
	expr *sitter.Node
}

// bindReturnedObjectFields transfers only direct keyed value fields from one unique local return slot.
func (w *goFlowWalker) bindReturnedObjectFields(target string, position int, call *sitter.Node) {
	calleeID, entry, ok := w.localReturnBody(call)
	if !ok || entry.Declaration == nil || entry.Declaration.Type() != "function_declaration" {
		return
	}
	returns, complete := goDirectCompositeReturnFields(entry.Body, position, w.src)
	if !complete || len(returns) == 0 {
		return
	}
	arguments := w.callArguments(call)
	params := w.em.Result.FileFactIndex.ParamsByOwners()[calleeID]
	modified := w.modifiedReturnParameters(entry.Body)
	returnObject := fmt.Sprintf("%s\x00return@%d:%d:%d", w.ownerID,
		basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row),
		basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column), position)
	w.memoryState()
	for _, fields := range returns {
		for _, field := range fields {
			formal, ok := w.returnParameter(field.expr, params)
			if !ok || modified[formal.ID] {
				continue
			}
			parameterPosition, ok := formal.Meta[basetypes.MetaPosition].(int)
			if !ok {
				continue
			}
			argumentIndex := basetypes.ZeroBasedParameterIndexFromParameterIndex(parameterPosition)
			if argumentIndex < 0 || argumentIndex >= len(arguments) {
				continue
			}
			argument := arguments[argumentIndex]
			location := valueflow.Location{ObjectID: returnObject, OwnerID: w.ownerID, Field: field.path}
			if field.expr.Type() == "identifier" {
				for _, source := range w.exprSources(argument) {
					if source != "" {
						w.memory.Write(location, []valueflow.Value{{ID: source, Candidate: true}}, true)
					}
				}
			}
			if object, bound := w.objectBinding(argument); bound && object.reference {
				reference := object.location(w.ownerID)
				reference.Candidate = true
				w.memory.BindReference(location, reference, true)
			}
		}
	}
	w.memory.CopyObjectWithWeakUpdate(returnObject, target, w.ownerID, w.controlDepth > 0)
	w.objects[target] = goObjectBinding{id: target}
	w.reportMemoryBudget(call)
}

// localReturnBody accepts only one same-file function declaration, never name-matches across files.
func (w *goFlowWalker) localReturnBody(call *sitter.Node) (string, functions.FunctionBody, bool) {
	if call == nil || w.functionBodies == nil || w.em.Result == nil || w.em.Result.FileFactIndex == nil || w.em.Result.LexicalIndex == nil || w.em.Result.LexicalSnapshot == nil || !w.em.Result.LexicalSnapshot.Complete {
		return "", functions.FunctionBody{}, false
	}
	function := goCallableBase(call.ChildByFieldName(operationSyntaxFunctionField))
	if function == nil || function.Type() != goBindingIdentifier {
		return "", functions.FunctionBody{}, false
	}
	name := function.Content(w.src)
	lookup := w.em.Result.LexicalIndex.Lookup(name, goLexicalPositionAt(function))
	// Declaration identity, not a matching name, proves the callee. A callback,
	// method or imported selector must never borrow a local function's summary.
	// TestReviewShadowedFunctionReturn guards this boundary.
	if lookup.Dynamic || lookup.State != basetypes.LexicalBound || lookup.Binding.Kind != basetypes.LexicalFunction {
		return "", functions.FunctionBody{}, false
	}
	candidates := w.em.Result.FileFactIndex.FunctionsNamed(name)
	var matched *basetypes.Node
	for _, candidate := range candidates {
		if candidate == nil || candidate.Kind != basetypes.KindFunction || candidate.FilePath != w.filePath || !lexical.ContainsDeclaration(candidate, []basetypes.LexicalPosition{lookup.Binding.Declaration}) {
			continue
		}
		if matched != nil {
			return "", functions.FunctionBody{}, false
		}
		matched = candidate
	}
	if matched == nil {
		return "", functions.FunctionBody{}, false
	}
	entry, ok := w.functionBodies.ByID[matched.ID]
	return matched.ID, entry, ok
}

// goDirectCompositeReturnFields requires every return for the selected slot to be a keyed value literal.
func goDirectCompositeReturnFields(body *sitter.Node, position int, src []byte) ([][]goReturnedField, bool) {
	var returns [][]goReturnedField
	complete := true
	var visit func(*sitter.Node)
	visit = func(node *sitter.Node) {
		if node == nil || !complete || node.Type() == "func_literal" {
			return
		}
		if node.Type() == "return_statement" {
			expressions := make([]*sitter.Node, 0)
			for index := 0; index < int(node.NamedChildCount()); index++ {
				expressions = append(expressions, expressionList(node.NamedChild(index))...)
			}
			if position >= len(expressions) {
				complete = false
				return
			}
			literal := goUnwrapParenthesized(expressions[position])
			if literal == nil || literal.Type() != "composite_literal" || !goStructCompositeLiteral(literal) {
				complete = false
				return
			}
			fields, ok := goKeyedCompositeFields(literal, "", src)
			if !ok {
				complete = false
				return
			}
			returns = append(returns, fields)
			return
		}
		for index := 0; index < int(node.NamedChildCount()); index++ {
			visit(node.NamedChild(index))
		}
	}
	visit(body)
	return returns, complete
}

func expressionList(node *sitter.Node) []*sitter.Node {
	if node == nil {
		return nil
	}
	if node.Type() != "expression_list" {
		return []*sitter.Node{node}
	}
	items := make([]*sitter.Node, 0, node.NamedChildCount())
	for index := 0; index < int(node.NamedChildCount()); index++ {
		items = append(items, node.NamedChild(index))
	}
	return items
}

// goKeyedCompositeFields returns only source-addressable keyed fields, recursively flattening nested value literals.
func goKeyedCompositeFields(literal *sitter.Node, prefix string, src []byte) ([]goReturnedField, bool) {
	body := literal.ChildByFieldName("body")
	if body == nil {
		return nil, false
	}
	var fields []goReturnedField
	for index := 0; index < int(body.NamedChildCount()); index++ {
		entry := body.NamedChild(index)
		if entry.Type() != "keyed_element" {
			return nil, false
		}
		key := goLiteralElement(entry.ChildByFieldName("key"))
		value := goLiteralElement(entry.ChildByFieldName("value"))
		if key == nil || key.Type() != "identifier" || value == nil {
			return nil, false
		}
		path := key.Content(src)
		if path == "" {
			return nil, false
		}
		if prefix != "" {
			path = prefix + "." + path
		}
		if value.Type() == "composite_literal" {
			nested, ok := goKeyedCompositeFields(value, path, src)
			if !ok {
				return nil, false
			}
			fields = append(fields, nested...)
			continue
		}
		fields = append(fields, goReturnedField{path: path, expr: value})
	}
	return fields, true
}

func goUnwrapParenthesized(node *sitter.Node) *sitter.Node {
	for node != nil && node.Type() == "parenthesized_expression" && node.NamedChildCount() > 0 {
		node = node.NamedChild(0)
	}
	return node
}

// returnParameter accepts an identifier only when lexical evidence resolves it to a callee parameter.
func (w *goFlowWalker) returnParameter(expression *sitter.Node, params []*basetypes.Node) (*basetypes.Node, bool) {
	if expression == nil || expression.Type() != "identifier" || w.em.Result.LexicalIndex == nil {
		return nil, false
	}
	name := expression.Content(w.src)
	position := basetypes.LexicalPosition{Line: basetypes.SourceLineFromTreeSitterRow(expression.StartPoint().Row), Column: basetypes.SourceColumnFromTreeSitterColumn(expression.StartPoint().Column)}
	lookup := w.em.Result.LexicalIndex.Lookup(name, position)
	if lookup.State != basetypes.LexicalBound || lookup.Binding.Kind != basetypes.LexicalParameter {
		return nil, false
	}
	for _, parameter := range params {
		if parameter != nil && parameter.Name == name && parameter.StartLine == lookup.Binding.Declaration.Line && parameter.StartCol == lookup.Binding.Declaration.Column {
			return parameter, true
		}
	}
	return nil, false
}
