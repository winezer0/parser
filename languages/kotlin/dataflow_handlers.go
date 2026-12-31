package kotlin

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// handleKotlinPropertyDeclaration handles val/var declarations and creates local variable nodes and value stream edges
func (w *ktFlowWalker) handleKotlinPropertyDeclaration(node *sitter.Node) {
	if node == nil {
		return
	}
	varDecl := kotlinFindChild(node, "variable_declaration")
	if varDecl == nil {
		return
	}
	name := ""
	for i := 0; i < int(varDecl.NamedChildCount()); i++ {
		child := varDecl.NamedChild(i)
		if child != nil && child.Type() == "simple_identifier" {
			name = child.Content(w.src)
			break
		}
	}
	if name == "" {
		return
	}
	line := int(varDecl.StartPoint().Row) + 1
	localID := w.ensureKotlinLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(varDecl.StartPoint().Column))
	// Find initialization expression: Find expression subnodes in property_declaration that are not variable_declaration
	initExpr := w.findKotlinPropertyInitExpr(node)
	var sources []string
	if ktUnderlyingCallExpression(initExpr) == nil {
		sources = w.flowSources(initExpr)
	}
	for _, srcID := range sources {
		w.emitKotlinAssignment(srcID, localID, varDecl)
	}
	w.recordKotlinCallResult(initExpr, localID, line)
	w.locationValues().BindConditionalObject(localID, w.locationObject(initExpr), w.ownerID, tsemitter.LocationAccess{Node: initExpr, Conditional: w.controlDepth > 0})
	if w.kotlinArrayLikeDeclaration(varDecl, initExpr) {
		w.kotlinRecordArrayObject(localID)
	}
	w.scope.bindings[name] = []string{localID}
	if initExpr != nil {
		if receiverType := w.resolveKotlinExprType(initExpr); receiverType != "" {
			w.scope.types[name] = receiverType
		}
	}
}

// findKotlinPropertyInitExpr finds the initialization expression in property_declaration
func (w *ktFlowWalker) findKotlinPropertyInitExpr(node *sitter.Node) *sitter.Node {
	return kotlinLocalDeclarationInit(node)
}

// handleKotlinAssignment handles assignment expressions
func (w *ktFlowWalker) handleKotlinAssignment(node *sitter.Node) {
	if node == nil {
		return
	}
	left := node.NamedChild(0)
	right := node.NamedChild(1)
	if left == nil || right == nil {
		return
	}
	if access, ok := w.memberLocation(left); ok {
		w.writeLocationValue(access, right)
		return
	}
	line := int(left.StartPoint().Row) + 1
	// Handling simple variable assignments
	if left.Type() == "simple_identifier" || w.isKotlinDirectAssignIdentifier(left) {
		name := w.kotlinAssignTargetName(left)
		if name == "" {
			return
		}
		if w.ownerReceiver != "" {
			if field, ok := w.fieldIndex[w.ownerReceiver+"::"+name]; ok && !kotlinLocalShadowsField(left, name, w.em.Result.LexicalIndex) {
				ownerID := kotlinFieldOwnerAt(left, w.em.Result, w.ownerID)
				w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: ownerID, To: basetypes.ToNode{ID: field.id, IsResolved: true}, Kind: basetypes.EdgeWrites, Line: line, SourceCol: basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column), Meta: map[string]any{basetypes.MetaReceiverType: w.ownerReceiver}}))
				for _, source := range w.flowSources(right) {
					w.emitKotlinAssignment(source, field.id, left)
				}
				return
			}
		}
		localID := w.ensureKotlinLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column))
		var sources []string
		if ktUnderlyingCallExpression(right) == nil {
			sources = w.flowSources(right)
		}
		for _, srcID := range sources {
			w.emitKotlinAssignment(srcID, localID, left)
		}
		w.recordKotlinCallResult(right, localID, line)
		previous := ""
		if bindings := w.scope.bindings[name]; len(bindings) == 1 {
			previous = bindings[0]
		}
		w.locationValues().BindConditionalObject(localID, w.locationObject(right), w.ownerID, tsemitter.LocationAccess{Node: right, Conditional: w.controlDepth > 0, Location: valueflow.Location{ObjectID: previous}})
		w.scope.bindings[name] = []string{localID}
		if receiverType := w.resolveKotlinExprType(right); receiverType != "" {
			w.scope.types[name] = receiverType
		}
		return
	}
	// Handle field assignments (e.g. p.x = value)
	if fields := w.extractKotlinAssignFieldAccess(left); fields.receiver != nil && fields.fieldName != "" {
		fieldID := w.kotlinAssignedFieldID(fields.receiver, fields.fieldName)
		for _, source := range w.flowSources(right) {
			if fieldID != "" {
				w.emitKotlinAssignment(source, fieldID, left)
			}
		}
		if w.mode == ktFlowFull {
			w.emitKotlinMemberWrite(fields.receiver, fields.fieldName, line)
		}
	}
}

// isKotlinDirectAssignIdentifier checks whether it is a directly assigned identifier
func (w *ktFlowWalker) isKotlinDirectAssignIdentifier(left *sitter.Node) bool {
	if left == nil {
		return false
	}
	if left.Type() == "directly_assignable_expression" && left.NamedChildCount() == 1 {
		child := left.NamedChild(0)
		return child != nil && child.Type() == "simple_identifier"
	}
	return false
}

// kotlinAssignTargetName gets the variable name of the assignment target
func (w *ktFlowWalker) kotlinAssignTargetName(left *sitter.Node) string {
	if left == nil {
		return ""
	}
	if left.Type() == "simple_identifier" {
		return left.Content(w.src)
	}
	if left.Type() == "directly_assignable_expression" && left.NamedChildCount() > 0 {
		child := left.NamedChild(0)
		if child != nil && child.Type() == "simple_identifier" {
			return child.Content(w.src)
		}
	}
	return ""
}

// ktAssignFieldAccess stores field access information
type ktAssignFieldAccess struct {
	receiver  *sitter.Node
	fieldName string
}

// extractKotlinAssignFieldAccess extracts field access information from the left side of the assignment
func (w *ktFlowWalker) extractKotlinAssignFieldAccess(left *sitter.Node) ktAssignFieldAccess {
	if left == nil {
		return ktAssignFieldAccess{}
	}
	var expr *sitter.Node
	if left.Type() == "directly_assignable_expression" {
		if left.NamedChildCount() > 0 {
			expr = left.NamedChild(0)
		}
	} else {
		expr = left
	}
	if expr == nil {
		return ktAssignFieldAccess{}
	}
	if expr.Type() == "navigation_expression" {
		receiver := kotlinNavigationReceiver(expr)
		fieldName := kotlinNavigationFieldName(expr, w.src)
		return ktAssignFieldAccess{receiver: receiver, fieldName: fieldName}
	}
	// Handle navigation_suffix in directly_assignable_expression (like c.value = 42)
	if expr.Type() == "simple_identifier" || expr.Type() == "this_expression" {
		for i := 1; i < int(left.NamedChildCount()); i++ {
			suffix := left.NamedChild(i)
			if suffix == nil || suffix.Type() != "navigation_suffix" {
				continue
			}
			fieldName := ""
			for j := 0; j < int(suffix.NamedChildCount()); j++ {
				child := suffix.NamedChild(j)
				if child != nil && child.Type() == "simple_identifier" {
					fieldName = child.Content(w.src)
					break
				}
			}
			return ktAssignFieldAccess{receiver: expr, fieldName: fieldName}
		}
	}
	return ktAssignFieldAccess{}
}

// handleKotlinCall handles the call expression and emits parameter edges
func (w *ktFlowWalker) handleKotlinCall(node *sitter.Node) {
	w.refineKotlinCallReceiver(node)
	if node == nil {
		return
	}
	callee := w.kotlinCallTarget(node)
	if callee.Name == "" && callee.ID == "" {
		return
	}
	args := kotlinFindValueArguments(node)
	if args == nil {
		return
	}
	line := int(node.StartPoint().Row) + 1
	calleeID := w.em.ToNodeID(callee)
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	w.recordKotlinCallEffects(node, callee, args)
	if w.mode == ktFlowFull && w.facts != nil && w.facts.HasBaseCompleteCallAt(w.ownerID, calleeID, line, col) {
		return
	}
	var baseFact basetypes.CallFact
	if w.mode == ktFlowBase {
		baseFact = basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: callee, CallLine: line, CallCol: col, BaseComplete: true}
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil || arg.Type() != "value_argument" {
			continue
		}
		argExpr := w.kotlinValueArgumentExpr(arg)
		if argExpr == nil {
			continue
		}
		sources := w.flowSources(argExpr)
		for _, srcID := range sources {
			if w.mode == ktFlowBase {
				baseFact.ArgumentFacts = append(baseFact.ArgumentFacts, basetypes.CallArgumentFact{Source: srcID, Position: basetypes.ParameterIndexFromZeroBased(i), Meta: map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i)}})
				continue
			}
			edge := w.em.Edge(tsemitter.EdgeSpec{
				From: srcID, To: callee, Kind: basetypes.EdgeArgOf, Line: line, SourceCol: col,
				Meta: map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i)},
			})
			w.em.Result.AddEdge(edge)
		}
		if w.mode == ktFlowBase && len(sources) == 0 && !isKotlinBaseSource(argExpr) {
			baseFact.BaseComplete = false
		}
	}
	if w.mode == ktFlowBase && w.facts != nil {
		w.facts.AddCall(baseFact)
	}
}

// kotlinValueArgumentExpr extracts the actual expression from value_argument
// Named parameters (e.g. func(name = value)) skip the first simple_identifier (parameter name),
// Returns the subsequent expression; the unnamed parameter directly returns the first subexpression.
func (w *ktFlowWalker) kotlinValueArgumentExpr(node *sitter.Node) *sitter.Node {
	if node == nil {
		return nil
	}
	var firstID *sitter.Node
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if child.Type() == "annotation" {
			continue
		}
		if child.Type() == "simple_identifier" && firstID == nil {
			firstID = child
			continue
		}
		return child
	}
	// When there is only simple_identifier, it itself is the parameter value (unnamed parameter scenario)
	if firstID != nil {
		return firstID
	}
	return nil
}

// handleKotlinNavigationExpression handles field reading (skipping being the target of a method call)
func (w *ktFlowWalker) handleKotlinNavigationExpression(node *sitter.Node) {
	if w.mode != ktFlowFull {
		return
	}
	if node == nil {
		return
	}
	// Skip every navigation node that belongs to a call target, including
	// nested navigation_suffix nodes in expressions such as 1.bump().
	if w.isKotlinCallTargetNavigation(node) {
		return
	}
	parent := node.Parent()
	// Skip cases that are already on the left side of an assignment (handled by handleKotlinAssignment)
	if parent != nil && parent.Type() == "assignment" {
		return
	}
	line := int(node.StartPoint().Row) + 1
	w.emitKotlinMemberRead(node, line)
}

func (w *ktFlowWalker) isKotlinCallTargetNavigation(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	current := node
	for current != nil {
		parent := current.Parent()
		if parent == nil {
			return false
		}
		if parent.Type() == "call_expression" {
			if parent.NamedChildCount() == 0 {
				return false
			}
			target := parent.NamedChild(0)
			if target == current {
				return true
			}
			return target != nil && current.Content(w.src) != "" && strings.Contains(target.Content(w.src), current.Content(w.src))
		}
		current = parent
	}
	return false
}

// handleKotlinJumpExpression handles the return value in the return statement
func (w *ktFlowWalker) handleKotlinJumpExpression(node *sitter.Node) {
	if node == nil {
		return
	}
	text := node.Content(w.src)
	if len(text) < 6 || text[:6] != "return" {
		return
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		value := node.NamedChild(i)
		w.emitKotlinReturnExpression(value)
	}
}

// emitKotlinReturnExpression handles explicit returns and lambda tail expressions.
func (w *ktFlowWalker) emitKotlinReturnExpression(value *sitter.Node) {
	if value == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(value.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(value.StartPoint().Column)
	if call := ktUnderlyingCallExpression(value); call != nil {
		w.recordKotlinCallResult(call, w.ownerID, line)
		return
	}
	for _, srcID := range w.flowSources(value) {
		if srcID == "" {
			continue
		}
		if w.mode == ktFlowBase && w.facts != nil {
			w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, SourceCol: col, Kind: basetypes.EdgeValueFlow})
			continue
		}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{From: srcID, To: w.em.Result.EndpointIdentity(w.ownerID), Kind: basetypes.EdgeValueFlow, SourceFile: w.filePath, Line: line, SourceCol: col}))
	}
}
