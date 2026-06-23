package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

type phpFlowScope struct {
	bindings map[string][]string
}

func newPhpFlowScope() *phpFlowScope {
	return &phpFlowScope{bindings: map[string][]string{}}
}

type phpFlowWalker struct {
	ownerID        string
	ownerStartLine int
	ownerReceiver  string
	filePath       string
	src            []byte
	scope          *phpFlowScope
	result         *basetypes.ExtractionResult
	emittedLocals  map[string]struct{}
	emittedParams  map[string]struct{}
}

func emitPhpDataflow(root *sitter.Node, filePath string, src []byte, result *basetypes.ExtractionResult) {
	if root == nil {
		return
	}
	funcRanges := langutils.BuildFuncRanges(result)
	walkPhpFunctions(root, funcRanges, func(fn *sitter.Node, ownerID string, startLine int) {
		body := fn.ChildByFieldName("body")
		if body == nil {
			return
		}
		receiver := phpCallerReceiverLookup(ownerID, result)
		walker := &phpFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: startLine,
			ownerReceiver:  receiver,
			filePath:       filePath,
			src:            src,
			scope:          newPhpFlowScope(),
			result:         result,
			emittedLocals:  map[string]struct{}{},
			emittedParams:  map[string]struct{}{},
		}
		walker.seedPhpParams(fn)
		walker.walk(body)
	})
}

func walkPhpFunctions(node *sitter.Node, ranges []langutils.FuncRange, visit func(fn *sitter.Node, ownerID string, startLine int)) {
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		if n.Type() == "function_definition" || n.Type() == "method_declaration" {
			ownerID := langutils.FindEnclosingFunc(ranges, int(n.StartPoint().Row)+1)
			if ownerID != "" {
				visit(n, ownerID, int(n.StartPoint().Row)+1)
			}
			return
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i))
		}
	}
	walk(node)
}

func (w *phpFlowWalker) seedPhpParams(fn *sitter.Node) {
	params := fn.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		p := params.NamedChild(i)
		if p == nil || p.Type() != "simple_parameter" {
			continue
		}
		variableNode := p.ChildByFieldName("variable_name")
		if variableNode == nil {
			variableNode = findPhpParamVariableName(p)
		}
		nameNode := findPhpNameInVariable(variableNode, w.src)
		name := strings.TrimPrefix(nameNode, "$")
		if name == "" {
			continue
		}
		paramID := string(basetypes.MakeToNodePARAM(w.ownerID, name, 0).ToNodeID())
		if _, ok := w.emittedParams[paramID]; !ok {
			w.emittedParams[paramID] = struct{}{}
			w.result.Nodes = append(w.result.Nodes, &basetypes.Node{
				ID: basetypes.NodeString(paramID), Kind: basetypes.KindParam, Name: name,
				FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1,
				EndLine: int(p.EndPoint().Row) + 1, Language: basetypes.LanguagePHP,
			})
			w.result.Edges = append(w.result.Edges, &basetypes.Edge{
				From: basetypes.NodeString(paramID), To: basetypes.NodeString(w.ownerID),
				Kind: basetypes.EdgeMemberOf, SourceFile: w.filePath, Line: int(p.StartPoint().Row) + 1,
			})
		}
		w.scope.bindings[name] = []string{paramID}
	}
}

func findPhpParamVariableName(node *sitter.Node) *sitter.Node {
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c != nil && c.Type() == "variable_name" {
			return c
		}
	}
	return nil
}

func findPhpNameInVariable(node *sitter.Node, src []byte) string {
	if node == nil {
		return ""
	}
	text := strings.TrimSpace(node.Content(src))
	return text
}

func phpCallerReceiverLookup(callerID string, result *basetypes.ExtractionResult) string {
	for _, n := range result.Nodes {
		if string(n.ID) == callerID {
			if r, ok := n.Meta[basetypes.MetaReceiver]; ok {
				if s, ok := r.(string); ok {
					return s
				}
			}
			return ""
		}
	}
	return ""
}

func (w *phpFlowWalker) walk(node *sitter.Node) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "assignment_expression":
		w.handlePhpAssignment(node)
	case "function_call_expression", "member_call_expression", "scoped_call_expression":
		w.handlePhpCall(node)
	case "return_statement":
		w.handlePhpReturn(node)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		w.walk(node.NamedChild(i))
	}
}
