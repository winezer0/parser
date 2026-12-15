package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// Summary work is bounded separately from retained object/location budgets.
const (
	goReturnSummaryDepthLimit = 8
	goReturnSummaryWorkLimit  = 64
)

type goReturnSummary struct {
	active    map[string]bool
	remaining int
}

// returnedObjectFields composes only source-bound parameter mappings through nonrecursive returns.
func (w *goFlowWalker) returnedObjectFields(call *sitter.Node, slot int, summary *goReturnSummary) ([][]goReturnedField, bool) {
	id, entry, ok := w.localReturnBody(call)
	if !ok || entry.Declaration == nil || entry.Declaration.Type() != "function_declaration" || summary.active[id] {
		return nil, false
	}
	if len(summary.active) >= goReturnSummaryDepthLimit || summary.remaining <= 0 {
		w.reportValueBudget(call)
		return nil, false
	}
	summary.remaining--
	summary.active[id] = true
	defer delete(summary.active, id)
	var returns [][]goReturnedField
	complete := true
	var visit func(*sitter.Node)
	visit = func(node *sitter.Node) {
		if node == nil || !complete || node.Type() == "func_literal" {
			return
		}
		if node.Type() == "return_statement" {
			fields, valid := w.returnStatementFields(node, slot, summary)
			complete = valid
			returns = append(returns, fields)
			return
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			visit(node.NamedChild(i))
		}
	}
	visit(entry.Body)
	return returns, complete && len(returns) > 0
}

// returnStatementFields keeps explicit slots distinct and supports Go's single-call tuple forwarding.
func (w *goFlowWalker) returnStatementFields(node *sitter.Node, slot int, summary *goReturnSummary) ([]goReturnedField, bool) {
	var expressions []*sitter.Node
	for i := 0; i < int(node.NamedChildCount()); i++ {
		expressions = append(expressions, expressionList(node.NamedChild(i))...)
	}
	if len(expressions) == 1 {
		if call := goUnwrapParenthesized(expressions[0]); call != nil && call.Type() == operationSyntaxCallExpression {
			return w.forwardedObjectFields(call, slot, summary)
		}
	}
	if slot < 0 || slot >= len(expressions) {
		return nil, false
	}
	expression := goUnwrapParenthesized(expressions[slot])
	if expression != nil && expression.Type() == operationSyntaxCallExpression {
		return w.forwardedObjectFields(expression, 0, summary)
	}
	if expression == nil || expression.Type() != "composite_literal" || !goStructCompositeLiteral(expression) {
		return nil, false
	}
	return goKeyedCompositeFields(expression, "", w.src)
}

// forwardedObjectFields substitutes unchanged callee parameters with their actual forwarding arguments.
func (w *goFlowWalker) forwardedObjectFields(call *sitter.Node, slot int, summary *goReturnSummary) ([]goReturnedField, bool) {
	id, entry, ok := w.localReturnBody(call)
	if !ok {
		return nil, false
	}
	returns, complete := w.returnedObjectFields(call, slot, summary)
	if !complete {
		return nil, false
	}
	params := w.em.Result.FileFactIndex.ParamsByOwners()[id]
	modified := w.modifiedReturnParameters(entry.Body)
	arguments := w.callArguments(call)
	var fields []goReturnedField
	for _, returned := range returns {
		for _, field := range returned {
			parameter, valid := w.returnParameter(field.expr, params)
			if !valid || modified[parameter.ID] {
				continue
			}
			position, valid := parameter.Meta[basetypes.MetaPosition].(int)
			index := basetypes.ZeroBasedParameterIndexFromParameterIndex(position)
			if valid && index >= 0 && index < len(arguments) {
				fields = append(fields, goReturnedField{path: field.path, expr: goUnwrapParenthesized(arguments[index])})
			}
		}
	}
	return fields, true
}
