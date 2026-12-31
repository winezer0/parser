package python

import (
	"github.com/winezer0/parser/basetypes"
	langnaming "github.com/winezer0/parser/languages/langutils/closure"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitPyClosureNodes walks a function body and emits lambda and nested function definitions as closure nodes.
func (h *PyHandler) emitPyClosureNodes(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter, tenv typeEnv, facts bool) {
	if body == nil {
		return
	}
	callableIDs := make(map[uint32]string)
	walkPyNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "lambda" && n.Type() != "generator_expression" && n.Type() != "function_definition" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		startCol := basetypes.SourceColumnFromTreeSitterColumn(n.StartPoint().Column)
		closureOwner := ownerID
		for parent := n.Parent(); parent != nil; parent = parent.Parent() {
			if parent.Type() == "lambda" || parent.Type() == "generator_expression" {
				if id := callableIDs[parent.StartByte()]; id != "" {
					closureOwner = id
				}
				break
			}
			if parent.Type() == "function_definition" {
				break
			}
		}
		meta := map[string]any{basetypes.MetaIsClosure: true}
		if receiver := pyCallerReceiverType(closureOwner, em.Result); receiver != "" && !pyCallableShadowsReceiver(n, src) {
			meta[basetypes.MetaReceiver] = receiver
		}
		node := em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
			Kind: basetypes.KindClosure, Name: langnaming.MakeClosureName(startLine),
			StartLine: startLine, StartCol: startCol, EndLine: int(n.EndPoint().Row) + 1,
			EndCol:   basetypes.SourceColumnFromTreeSitterColumn(n.EndPoint().Column),
			Language: basetypes.LanguagePython, Meta: meta,
		})
		closureID := node.ID
		if n.Type() == "lambda" || n.Type() == "generator_expression" {
			callableIDs[n.StartByte()] = closureID
		}
		if !facts {
			em.Result.AddNode(node)
			emitPyNestedCallableOwner(n, closureOwner, em)
			if n.Type() == "lambda" {
				h.emitPyParamNodes(closureID, n.ChildByFieldName("parameters"), src, em, startLine)
			}
			em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
				From: closureID, To: basetypes.ToNode{ID: closureOwner, IsResolved: true}, Kind: basetypes.EdgeMemberOf,
				Line: startLine, Origin: basetypes.OriginASTResolved,
			}))
		} else {
			if n.Type() == "generator_expression" {
				h.emitPyGeneratorCaptures(closureID, n, src, startLine, em)
			} else {
				h.emitPyClosureCaptures(closureID, n, src, startLine, em)
			}
			if n.Type() == "lambda" {
				h.emitPyLambdaFieldReads(closureID, n, src, em, tenv)
			}
		}
		// Do not enter nested function children to avoid duplicate detection.
		return n.Type() != "function_definition"
	})
}

// emitPyNestedCallableOwner gives the named representation the same grammar-proven lexical owner.
func emitPyNestedCallableOwner(syntax *sitter.Node, owner string, em *tsemitter.NodeEmitter) {
	if syntax.Type() != operationCallableKind0 {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(syntax.StartPoint().Row)
	column := basetypes.SourceColumnFromTreeSitterColumn(syntax.StartPoint().Column)
	for _, node := range em.Result.Nodes {
		if node.Kind != basetypes.KindFunction || node.StartLine != line || node.StartCol != column {
			continue
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{From: node.ID, To: em.Result.EndpointIdentity(owner),
			Kind: basetypes.EdgeMemberOf, SourceNode: syntax, Origin: basetypes.OriginASTResolved}))
	}
}

// pyCallableShadowsReceiver checks whether parameters replace self or cls.
func pyCallableShadowsReceiver(callable *sitter.Node, src []byte) bool {
	params := callable.ChildByFieldName("parameters")
	if params == nil {
		return false
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		name := extractPyParamName(params.NamedChild(i), src)
		if name == "self" || name == "cls" {
			return true
		}
	}
	return false
}

// pyLambdaBodyOwner returns the closure owning an expression inside a lambda body.
func pyLambdaBodyOwner(node *sitter.Node, result *basetypes.ExtractionResult) string {
	if node == nil || result == nil {
		return ""
	}
	for parent := node.Parent(); parent != nil; parent = parent.Parent() {
		if parent.Type() == "generator_expression" {
			if !pyInsideFirstGeneratorIterable(node, parent) {
				return pyClosureIDAt(parent, result)
			}
			continue
		}
		if parent.Type() != "lambda" {
			continue
		}
		body := parent.ChildByFieldName("body")
		if body == nil || node.StartByte() < body.StartByte() || node.EndByte() > body.EndByte() {
			continue
		}
		return pyClosureIDAt(parent, result)
	}
	return ""
}

// pyInsideFirstGeneratorIterable identifies the eager iterable expression.
func pyInsideFirstGeneratorIterable(node, generator *sitter.Node) bool {
	right := pyFirstGeneratorIterable(generator)
	return right != nil && node.StartByte() >= right.StartByte() && node.EndByte() <= right.EndByte()
}

// pyFirstGeneratorIterable returns the iterable evaluated at creation time.
func pyFirstGeneratorIterable(generator *sitter.Node) *sitter.Node {
	for i := 0; i < int(generator.NamedChildCount()); i++ {
		clause := generator.NamedChild(i)
		if clause == nil || clause.Type() != "for_in_clause" {
			continue
		}
		return clause.ChildByFieldName("right")
	}
	return nil
}

// pyClosureIDAt finds a closure node by the lambda's exact source position.
func pyClosureIDAt(lambda *sitter.Node, result *basetypes.ExtractionResult) string {
	if lambda == nil || result == nil {
		return ""
	}
	line := int(lambda.StartPoint().Row) + 1
	col := basetypes.SourceColumnFromTreeSitterColumn(lambda.StartPoint().Column)
	for _, candidate := range result.Nodes {
		if candidate.Kind == basetypes.KindClosure && candidate.StartLine == line && candidate.StartCol == col {
			return candidate.ID
		}
	}
	return ""
}

// emitPyLambdaFieldReads emits only accesses owned by this lambda body.
func (h *PyHandler) emitPyLambdaFieldReads(ownerID string, lambda *sitter.Node, src []byte, em *tsemitter.NodeEmitter, tenv typeEnv) {
	body := lambda.ChildByFieldName("body")
	var visit func(*sitter.Node) bool
	visit = func(node *sitter.Node) bool {
		if node.Type() == "lambda" {
			// Defaults are evaluated by the enclosing callable; the body is not.
			walkPyNodes(node.ChildByFieldName("parameters"), visit)
			return false
		}
		if node.Type() == "generator_expression" {
			for i := 0; i < int(node.NamedChildCount()); i++ {
				clause := node.NamedChild(i)
				if clause != nil && clause.Type() == "for_in_clause" {
					walkPyNodes(clause.ChildByFieldName("right"), visit)
					break
				}
			}
			return false
		}
		if node.Type() == "function_definition" || node.Type() == "class_definition" {
			return false
		}
		if node.Type() != "attribute" || isPyCallTarget(node) || isPyWriteContext(node) {
			return true
		}
		expr := pyCapturePropExpr(node, src)
		if expr.name != "" {
			h.emitPyPropEdge(em.FilePath, em.Result, ownerID, expr, basetypes.EdgeReads, tenv, em)
		}
		return true
	}
	walkPyNodes(body, visit)
}

// emitPyClosureCaptures detects outer variables captured by nested functions or lambdas and emits EdgeCaptures edges.
func (h *PyHandler) emitPyClosureCaptures(
	ownerID string, funcNode *sitter.Node, src []byte,
	line int, em *tsemitter.NodeEmitter,
) {
	body := funcNode.ChildByFieldName("body")
	if body == nil {
		return
	}
	// Collect function parameter names.
	params := collectPyParamNames(funcNode, src)
	// Collect local variable names assigned in the function body.
	locals := collectPyLocalAssigns(body, src)
	// Merge the exclusion set.
	excluded := make(map[string]bool)
	for _, p := range params {
		excluded[p] = true
	}
	for _, l := range locals {
		excluded[l] = true
	}
	// Walk the function body and collect outer references.
	captured := collectPyCapturedVars(body, src, excluded)
	h.emitPyCaptureEdges(ownerID, captured, line, em)
}

// emitPyGeneratorCaptures records free names evaluated while iterating.
func (h *PyHandler) emitPyGeneratorCaptures(ownerID string, generator *sitter.Node, src []byte, line int, em *tsemitter.NodeEmitter) {
	excluded := map[string]bool{}
	for i := 0; i < int(generator.NamedChildCount()); i++ {
		clause := generator.NamedChild(i)
		if clause == nil || clause.Type() != "for_in_clause" {
			continue
		}
		walkPyNodes(clause.ChildByFieldName("left"), func(target *sitter.Node) bool {
			if target.Type() == "identifier" {
				excluded[target.Content(src)] = true
			}
			return true
		})
	}
	captured := map[string]bool{}
	for _, name := range collectPyCapturedVars(generator.ChildByFieldName("body"), src, excluded) {
		captured[name] = true
	}
	first := pyFirstGeneratorIterable(generator)
	for i := 0; i < int(generator.NamedChildCount()); i++ {
		clause := generator.NamedChild(i)
		if clause == nil || clause.Equal(generator.ChildByFieldName("body")) {
			continue
		}
		part := clause
		if clause.Type() == "for_in_clause" {
			part = clause.ChildByFieldName("right")
		}
		if part == nil || first != nil && part.Equal(first) {
			continue
		}
		for _, name := range collectPyCapturedVars(part, src, excluded) {
			captured[name] = true
		}
	}
	names := make([]string, 0, len(captured))
	for name := range captured {
		names = append(names, name)
	}
	h.emitPyCaptureEdges(ownerID, names, line, em)
}

// emitPyCaptureEdges emits unresolved captured-name references.
func (h *PyHandler) emitPyCaptureEdges(ownerID string, captured []string, line int, em *tsemitter.NodeEmitter) {
	for _, varName := range captured {
		toNode := basetypes.ToNode{
			NodeKind: basetypes.KindVariable, Name: varName,
			Language: basetypes.LanguagePython, IsResolved: false,
		}
		em.Result.AddEdge(em.Edge(tsemitter.EdgeSpec{
			From: ownerID, To: toNode, Kind: basetypes.EdgeCaptures, Line: line,
			Origin:         basetypes.OriginASTInferred,
			Meta:           map[string]any{basetypes.MetaCapturedVar: varName},
			Classification: basetypes.TargetClassification{State: basetypes.ResolutionUnresolved},
		}))
	}
}

func collectPyParamNames(funcNode *sitter.Node, src []byte) []string {
	params := funcNode.ChildByFieldName("parameters")
	if params == nil {
		return nil
	}
	var names []string
	for i := 0; i < int(params.NamedChildCount()); i++ {
		param := params.NamedChild(i)
		if param == nil {
			continue
		}
		name := extractPyParamName(param, src)
		if name != "" && name != "self" && name != "cls" {
			names = append(names, name)
		}
	}
	return names
}

// collectPyLocalAssigns collects local variable names assigned in the function body.
func collectPyLocalAssigns(body *sitter.Node, src []byte) []string {
	locals := make(map[string]bool)
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		t := n.Type()
		// Skip nested functions and classes.
		if t == "function_definition" || t == "class_definition" || t == "lambda" || t == "generator_expression" {
			return
		}
		if t == "assignment" {
			left := n.ChildByFieldName("left")
			if left != nil && left.Type() == "identifier" {
				locals[left.Content(src)] = true
			}
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(body)
	result := make([]string, 0, len(locals))
	for name := range locals {
		result = append(result, name)
	}
	return result
}

// collectPyCapturedVars collects outer variables referenced in the function body.
func collectPyCapturedVars(body *sitter.Node, src []byte, excluded map[string]bool) []string {
	captured := make(map[string]bool)
	var walk func(n *sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		t := n.Type()
		// Skip nested functions, classes, and lambdas.
		if t == "generator_expression" {
			walk(pyFirstGeneratorIterable(n))
			return
		}
		if t == "function_definition" || t == "class_definition" || t == "lambda" {
			return
		}
		if t == "identifier" {
			name := n.Content(src)
			if name == "" || name == "self" || name == "cls" || name == "_" ||
				excluded[name] || isPythonBuiltin(name) || captured[name] {
				return
			}
			// Skip identifiers used as call targets: VulnChild(), func_name().
			if parent := n.Parent(); parent != nil {
				if parent.Type() == "call" {
					if fn := parent.ChildByFieldName("function"); fn != nil && fn.Equal(n) {
						return
					}
				}
				// Skip method names in attribute access: run in child.run.
				if parent.Type() == "attribute" {
					if attr := parent.ChildByFieldName("attribute"); attr != nil && attr.Equal(n) {
						return
					}
				}
			}
			captured[name] = true
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(body)
	result := make([]string, 0, len(captured))
	for name := range captured {
		result = append(result, name)
	}
	return result
}
