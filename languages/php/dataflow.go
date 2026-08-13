package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type phpFlowScope struct {
	bindings map[string][]string
}

type phpFlowMode uint8

const (
	phpFlowFull phpFlowMode = iota
	phpFlowBase
	phpFlowReturnsTo
)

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
	em             *tsemitter.NodeEmitter
	emittedLocals  map[string]struct{}
	emittedParams  map[string]struct{}
	mode           phpFlowMode
	facts          *basetypes.FlowFactCache
}

func (h *PhpHandler) emitPhpDataflow(filePath string, src []byte, em *tsemitter.NodeEmitter, mode phpFlowMode, facts *basetypes.FlowFactCache, candidates map[string]bool) {
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := langutils.BuildFuncRanges(em.Result)
	walkPhpFunctions(root, funcRanges, func(fn *sitter.Node, ownerID string, startLine int) {
		if mode == phpFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			return
		}
		body := fn.ChildByFieldName("body")
		if body == nil {
			return
		}
		receiver := phpCallerReceiverLookup(ownerID, em.Result)
		walker := &phpFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: startLine,
			ownerReceiver:  receiver,
			filePath:       filePath,
			src:            src,
			scope:          newPhpFlowScope(),
			em:             em,
			emittedLocals:  map[string]struct{}{},
			emittedParams:  map[string]struct{}{},
			mode:           mode,
			facts:          facts,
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
		paramID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: 0, FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1, IsResolved: false}, w.em.Context)
		if _, ok := w.emittedParams[paramID]; !ok {
			w.emittedParams[paramID] = struct{}{}
			node := &basetypes.Node{
				ID: paramID, Kind: basetypes.KindParam, Name: name,
				FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1,
				EndLine: int(p.EndPoint().Row) + 1, Language: basetypes.LanguagePHP,
			}
			w.em.Result.AddNode(w.em.PrepareNode(node))
			edge := &basetypes.Edge{
				From: paramID, To: w.ownerID,
				Kind: basetypes.EdgeMemberOf, SourceFile: w.filePath, Line: int(p.StartPoint().Row) + 1,
			}
			w.em.Result.AddEdge(w.em.PrepareEdge(edge))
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
		if n.ID == callerID {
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
