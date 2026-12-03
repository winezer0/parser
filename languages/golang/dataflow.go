package golang

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// goFlowScope tracks reaching values by lexical declaration, independently of shadowing.
type goFlowScope struct {
	bindings map[string][]string
}

type goFlowMode uint8

const (
	goFlowFull goFlowMode = iota
	goFlowBase
)

func newGoFlowScope() *goFlowScope {
	return &goFlowScope{bindings: map[string][]string{}}
}

// goFlowWalker carries the state needed for dataflow emission per function
type goFlowWalker struct {
	handler              *GoHandler
	ownerID              string
	ownerStartLine       int
	filePath             string
	src                  []byte
	scope                *goFlowScope
	em                   *tsemitter.NodeEmitter
	emittedLocals        map[string]string
	imports              map[string]string
	tenv                 typeEnv
	paramsByFunc         map[string]typeEnv
	topLevelFuncs        map[string]struct{}
	mode                 goFlowMode
	facts                *basetypes.FlowFactBuilder
	memory               *valueflow.State
	locationValues       *tsemitter.LocationValues
	objects              map[string]goObjectBinding
	controlDepth         int
	loopDepth            int
	memoryBudgetReported bool
	channelOwner         string
	channelReads         map[string][]string
	asyncDepth           int
	effectsSeen          map[goCallSpan]bool
	functionBodies       *functions.FunctionBodyIndex
}

// emitGoDataflow emits CPG-lite dataflow primitives: EdgeValueFlow, EdgeArgOf, EdgeReturnsTo
func (h *GoHandler) emitGoDataflow(ownerID string, ownerStartLine int, body *sitter.Node, paramsByName map[string][]string, imports map[string]string, tenv typeEnv, paramsByFunc map[string]typeEnv, topLevelFuncs map[string]struct{}, functionBodies *functions.FunctionBodyIndex, src []byte, em *tsemitter.NodeEmitter, mode goFlowMode, facts *basetypes.FlowFactBuilder) {
	if body == nil {
		return
	}
	scope := newGoFlowScope()
	walker := &goFlowWalker{
		handler:        h,
		ownerID:        ownerID,
		ownerStartLine: ownerStartLine,
		filePath:       em.FilePath,
		src:            src,
		scope:          scope,
		em:             em,
		emittedLocals:  map[string]string{},
		imports:        imports,
		tenv:           tenv,
		paramsByFunc:   paramsByFunc,
		topLevelFuncs:  topLevelFuncs,
		mode:           mode,
		facts:          facts,
		functionBodies: functionBodies,
	}
	walker.seedParameterBindings(paramsByName)
	walker.walk(body)
}

func buildGoParamIDsByFunc(result *basetypes.ExtractionResult, filePath string) map[string]map[string][]string {
	out := make(map[string]map[string][]string)
	if result != nil && result.FileFactIndex != nil {
		for ownerID, params := range result.FileFactIndex.ParamsByOwners() {
			for _, node := range params {
				if node == nil || node.FilePath != filePath || node.Name == "" {
					continue
				}
				if out[ownerID] == nil {
					out[ownerID] = make(map[string][]string)
				}
				out[ownerID][node.Name] = append(out[ownerID][node.Name], node.ID)
			}
		}
		return out
	}
	nodesByID := make(map[string]*basetypes.Node)
	if result == nil {
		return out
	}
	for _, node := range result.Nodes {
		if node != nil && node.Kind == basetypes.KindParam && node.FilePath == filePath {
			nodesByID[node.ID] = node
		}
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeParamOf {
			continue
		}
		node := nodesByID[edge.From]
		if node == nil || node.Name == "" {
			continue
		}
		if out[edge.To] == nil {
			out[edge.To] = make(map[string][]string)
		}
		out[edge.To][node.Name] = append(out[edge.To][node.Name], node.ID)
	}
	return out
}

// isGenericFunctionCall identifies Tree-sitter's ambiguous generic call representation.
func (w *goFlowWalker) isGenericFunctionCall(n *sitter.Node) bool {
	if n == nil || n.Type() != "type_conversion_expression" {
		return false
	}
	genericType := n.ChildByFieldName("type")
	if genericType == nil || genericType.Type() != "generic_type" {
		return false
	}
	base := genericType.ChildByFieldName("type")
	if base == nil || (base.Type() != "identifier" && base.Type() != "type_identifier") {
		return false
	}
	_, ok := w.topLevelFuncs[base.Content(w.src)]
	return ok
}
