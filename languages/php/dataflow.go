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
	facts          *basetypes.FlowFactBuilder
}

func (h *PhpHandler) emitPhpDataflow(filePath string, src []byte, em *tsemitter.NodeEmitter, mode phpFlowMode, facts *basetypes.FlowFactBuilder, candidates map[string]bool, functionBodies *langutils.FunctionBodyIndex, closureBodies map[string]*sitter.Node) {
	root := em.Root
	if root == nil {
		return
	}
	funcRangeIndex := basetypes.BuildFuncRangeIndex(em.Result)
	if functionBodies == nil {
		functionBodies = langutils.BuildFunctionBodyIndex(root, funcRangeIndex, "function_definition", "method_declaration")
	}
	for _, ownerID := range functionBodies.Order {
		entry := functionBodies.ByID[ownerID]
		fn := entry.Declaration
		if mode == phpFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			continue
		}
		body := entry.Body
		if body == nil {
			continue
		}
		receiver := phpCallerReceiverLookup(ownerID, em.Result)
		walker := &phpFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: entry.StartLine,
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
	}
	for closureID, closure := range closureBodies {
		if closure == nil || (mode == phpFlowFull && len(candidates) > 0 && !candidates[closureID]) {
			continue
		}
		body := closure.ChildByFieldName("body")
		if body == nil {
			body = closure
		}
		walker := &phpFlowWalker{
			ownerID:        closureID,
			ownerStartLine: int(closure.StartPoint().Row) + 1,
			ownerReceiver:  phpClosureOwnerReceiver(closureID, em.Result),
			filePath:       filePath,
			src:            src,
			scope:          newPhpFlowScope(),
			em:             em,
			emittedLocals:  map[string]struct{}{},
			emittedParams:  map[string]struct{}{},
			mode:           mode,
			facts:          facts,
		}
		walker.seedPhpParams(closure)
		walker.walk(body)
	}
}

func phpClosureOwnerReceiver(closureID string, result *basetypes.ExtractionResult) string {
	if result == nil {
		return ""
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.From != closureID || edge.Kind != basetypes.EdgeMemberOf {
			continue
		}
		return phpCallerReceiverLookup(edge.To, result)
	}
	return ""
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
		paramID := ""
		if index := w.em.Result.FileFactIndex; index != nil {
			if existing := index.Params(w.ownerID, name); len(existing) > 0 && existing[0] != nil {
				paramID = existing[0].ID
			}
		}
		if paramID == "" {
			paramID = w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: 0, FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1, StartCol: int(p.StartPoint().Column), IsResolved: false})
		}
		if _, ok := w.emittedParams[paramID]; !ok {
			w.emittedParams[paramID] = struct{}{}
			w.em.Result.AddNode(w.em.Node(tsemitter.NodeSpec{
				ID: paramID, Kind: basetypes.KindParam, Name: name,
				FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1,
				EndLine: int(p.EndPoint().Row) + 1, Language: basetypes.LanguagePHP,
			}))
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: paramID, To: basetypes.ToNodeFromID(w.ownerID),
				Kind: basetypes.EdgeMemberOf, SourceFile: w.filePath, Line: int(p.StartPoint().Row) + 1,
			}))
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
	if result != nil && result.FileFactIndex != nil {
		return result.FileFactIndex.Receiver(callerID)
	}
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
	if node.Type() == "anonymous_function" || node.Type() == "arrow_function" || node.Type() == "function_definition" || node.Type() == "method_declaration" {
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
