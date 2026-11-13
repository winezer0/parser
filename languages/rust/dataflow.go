package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type rsFlowScope struct {
	bindings map[string][]string
}

type rsFlowMode uint8

const (
	rsFlowFull rsFlowMode = iota
	rsFlowBase
)

func newRsFlowScope() *rsFlowScope {
	return &rsFlowScope{bindings: map[string][]string{}}
}

type rsFlowWalker struct {
	locations            *tsemitter.LocationValues
	locationKinds        map[string]rsLocationKind
	locationContentRoots map[string]string
	controlDepth         int
	expressions          rustExpressionContext
	ownerID              string
	ownerStartLine       int
	ownerReceiver        string
	filePath             string
	src                  []byte
	scope                *rsFlowScope
	em                   *tsemitter.NodeEmitter
	emittedLocals        map[string]struct{}
	emittedParams        map[string]struct{}
	blockTailSources     map[uint32][]string
	mode                 rsFlowMode
	facts                *basetypes.FlowFactBuilder
}

func (h *RustHandler) emitRsDataflow(em *tsemitter.NodeEmitter, src []byte, mode rsFlowMode, facts *basetypes.FlowFactBuilder, candidates map[string]bool, functionBodies *functions.FunctionBodyIndex) {
	filePath := em.FilePath
	root := em.Root
	if root == nil {
		return
	}
	funcRangeIndex := basetypes.BuildFuncRangeIndex(em.Result)
	if functionBodies == nil {
		functionBodies = functions.BuildFunctionBodyIndex(root, funcRangeIndex, "function_item", "function_signature_item")
	}
	for _, ownerID := range functionBodies.Order {
		entry := functionBodies.ByID[ownerID]
		fn := entry.Declaration
		if mode == rsFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			continue
		}
		body := entry.Body
		if body == nil {
			continue
		}
		receiver := rsCallerReceiverLookup(ownerID, em.Result)
		walker := &rsFlowWalker{
			expressions:      newRustExpressionContext(src, em.Result, root),
			ownerID:          ownerID,
			ownerStartLine:   entry.StartLine,
			ownerReceiver:    receiver,
			filePath:         filePath,
			src:              src,
			scope:            newRsFlowScope(),
			em:               em,
			emittedLocals:    map[string]struct{}{},
			emittedParams:    map[string]struct{}{},
			blockTailSources: map[uint32][]string{},
			mode:             mode,
			facts:            facts,
		}
		walker.seedRsParams(fn)
		walker.walk(body)
		if fn.Type() == operationSyntaxClosureExpression && body.Type() != operationSyntaxBlock {
			walker.emitRsReturnSources(body, basetypes.SourceLineFromTreeSitterRow(body.StartPoint().Row))
		} else {
			walker.handleRsTailReturn(body)
		}
	}
}

func (w *rsFlowWalker) seedRsParams(fn *sitter.Node) {
	params := fn.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		p := params.NamedChild(i)
		if p == nil {
			continue
		}
		name := rustParamName(p, w.src)
		token := rustParameterToken(p)
		if token == nil {
			continue
		}
		if name == "" {
			continue
		}
		paramID := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(p.StartPoint().Column), IsResolved: false})
		if _, ok := w.emittedParams[paramID]; !ok {
			w.emittedParams[paramID] = struct{}{}
			node := w.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
				ID: paramID, Kind: basetypes.KindParam, Name: name,
				FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(p.StartPoint().Column),
				EndLine: int(p.EndPoint().Row) + 1, EndCol: basetypes.SourceColumnFromTreeSitterColumn(p.EndPoint().Column), Language: basetypes.LanguageRust,
			})
			w.em.Result.AddNode(node)
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: paramID, To: basetypes.ToNode{ID: w.ownerID, IsResolved: true},
				Kind: basetypes.EdgeParamOf, Line: int(p.StartPoint().Row) + 1,
			}))
		}
		w.scope.bindings[w.bindingKey(token, true)] = []string{paramID}
		w.seedRsReferenceParameter(paramID, p)
	}
}

// seedRsReferenceParameter retains explicit parameter permissions for later call effects.
func (w *rsFlowWalker) seedRsReferenceParameter(id string, parameter *sitter.Node) {
	mode := sourceReferenceMode(parameter, w.src)
	if mode != basetypes.ReferenceReadWrite && mode != basetypes.ReferenceReadOnly {
		return
	}
	if w.locationKinds == nil {
		w.locationKinds = make(map[string]rsLocationKind)
	}
	w.locationKinds[id] = rsLocationBorrow
	if mode == basetypes.ReferenceReadWrite {
		w.locationKinds[id] = rsLocationMutableBorrow
	}
}

func rsCallerReceiverLookup(callerID string, result *basetypes.ExtractionResult) string {
	if result == nil {
		return ""
	}
	if result != nil && result.FileFactIndex != nil {
		return result.FileFactIndex.Receiver(callerID)
	}
	for _, n := range result.Nodes {
		if n == nil {
			continue
		}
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

func (w *rsFlowWalker) walk(node *sitter.Node) {
	if node == nil {
		return
	}
	if rustConditionalLocation(node) {
		w.controlDepth++
		defer func() { w.controlDepth-- }()
	}
	if node.Type() == "function_item" || node.Type() == "function_signature_item" || node.Type() == "closure_expression" {
		return
	}
	if node.Type() == "block" {
		outer := w.scope.bindings
		scoped := make(map[string][]string, len(outer))
		for name, ids := range outer {
			scoped[name] = append([]string(nil), ids...)
		}
		w.scope.bindings = scoped
		defer func() {
			// Assignments to enclosing slots survive a block; its declarations do not.
			for key := range outer {
				outer[key] = scoped[key]
			}
			w.scope.bindings = outer
		}()
	}
	switch node.Type() {
	case "call_expression":
		w.handleRsCall(node)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		w.walk(node.NamedChild(i))
	}
	if node.Type() == "assignment_expression" {
		// The RHS, including call arguments, consumes the preceding definition.
		w.handleRsAssignment(node)
	}
	if node.Type() == "let_declaration" {
		w.handleRsLetDecl(node)
	}
	if node.Type() == "block" {
		if tail := rustTailExpression(node, w.src); tail != nil {
			w.blockTailSources[node.StartByte()] = w.exprSources(tail)
		}
	}
	if node.Type() == "return_expression" {
		w.handleRsReturn(node)
	}
}
