package python

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// emitPyClosureNodes walks a function body and emits lambda and nested function definitions as closure nodes.
func (h *PyHandler) emitPyClosureNodes(ownerID string, body *sitter.Node, src []byte, em *tsemitter.NodeEmitter) {
	filePath := em.FilePath
	result := em.Result
	if body == nil {
		return
	}
	walkPyNodes(body, func(n *sitter.Node) bool {
		if n.Type() != "lambda" && n.Type() != "function_definition" {
			return true
		}
		startLine := int(n.StartPoint().Row) + 1
		node := &basetypes.Node{
			Kind:      basetypes.KindClosure,
			Name:      basetypes.MakeClosureName(startLine),
			FilePath:  filePath,
			StartLine: startLine,
			EndLine:   int(n.EndPoint().Row) + 1,
			Language:  basetypes.LanguagePython,
			Meta:      map[string]any{basetypes.MetaIsClosure: true},
		}
		node = em.PrepareNode(node)
		closureID := node.ID
		result.AddNode(node)
		edge := &basetypes.Edge{
			From:       closureID,
			To:         ownerID,
			Kind:       basetypes.EdgeMemberOf,
			SourceFile: filePath,
			Line:       startLine,
			Origin:     basetypes.OriginASTResolved,
		}
		result.AddEdge(em.PrepareEdge(edge))
		h.emitPyClosureCaptures(closureID, n, src, filePath, startLine, result)
		// Do not enter nested function children to avoid duplicate detection.
		return n.Type() == "lambda"
	})
}

// pyFuncBody finds the function body AST node from a result node.
func pyFuncBody(n *basetypes.Node, root *sitter.Node, src []byte) *sitter.Node {
	var findDecl func(*sitter.Node) *sitter.Node
	findDecl = func(node *sitter.Node) *sitter.Node {
		if node == nil {
			return nil
		}
		startLine := int(node.StartPoint().Row) + 1
		endLine := int(node.EndPoint().Row) + 1
		if startLine == n.StartLine && endLine == n.EndLine {
			if body := node.ChildByFieldName("body"); body != nil {
				return body
			}
			return nil
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			if found := findDecl(node.NamedChild(i)); found != nil {
				return found
			}
		}
		return nil
	}
	return findDecl(root)
}

// emitPyClosureCaptures detects outer variables captured by nested functions or lambdas and emits EdgeCaptures edges.
func (h *PyHandler) emitPyClosureCaptures(
	ownerID string, funcNode *sitter.Node, src []byte,
	filePath string, line int,
	result *basetypes.ExtractionResult,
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
	for _, varName := range captured {
		toNode := basetypes.ToNode{
			NodeKind: basetypes.KindType, Name: varName,
			Language: basetypes.LanguagePython, IsResolved: false,
		}
		edge := basetypes.MakeEdge(ownerID, toNode, basetypes.EdgeCaptures, filePath, line)
		edge.Source = basetypes.SourceUnknown
		edge.Origin = basetypes.OriginASTInferred
		edge.Meta = map[string]any{basetypes.MetaCapturedVar: varName}
		result.AddEdge(edge)
	}
}

// collectPyParamNames collects function parameter names.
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
		if t == "function_definition" || t == "class_definition" || t == "lambda" {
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
