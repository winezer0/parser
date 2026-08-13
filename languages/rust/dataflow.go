package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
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
	rsFlowReturnsTo
)

func newRsFlowScope() *rsFlowScope {
	return &rsFlowScope{bindings: map[string][]string{}}
}

type rsFlowWalker struct {
	ownerID        string
	ownerStartLine int
	ownerReceiver  string
	filePath       string
	src            []byte
	scope          *rsFlowScope
	em             *tsemitter.NodeEmitter
	emittedLocals  map[string]struct{}
	emittedParams  map[string]struct{}
	mode           rsFlowMode
	facts          *basetypes.FlowFactCache
}

func (h *RustHandler) emitRsDataflow(em *tsemitter.NodeEmitter, src []byte, mode rsFlowMode, facts *basetypes.FlowFactCache, candidates map[string]bool) {
	filePath := em.FilePath
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := langutils.BuildFuncRanges(em.Result)
	walkRsFunctions(root, funcRanges, func(fn *sitter.Node, ownerID string, startLine int) {
		if mode == rsFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			return
		}
		body := fn.ChildByFieldName("body")
		if body == nil {
			return
		}
		receiver := rsCallerReceiverLookup(ownerID, em.Result)
		walker := &rsFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: startLine,
			ownerReceiver:  receiver,
			filePath:       filePath,
			src:            src,
			scope:          newRsFlowScope(),
			em:             em,
			emittedLocals:  map[string]struct{}{},
			emittedParams:  map[string]struct{}{},
			mode:           mode,
			facts:          facts,
		}
		walker.seedRsParams(fn)
		walker.walk(body)
	})
}

func walkRsFunctions(node *sitter.Node, ranges []langutils.FuncRange, visit func(fn *sitter.Node, ownerID string, startLine int)) {
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		if n.Type() == "function_item" || n.Type() == "function_signature_item" {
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

func (w *rsFlowWalker) seedRsParams(fn *sitter.Node) {
	params := fn.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		p := params.NamedChild(i)
		if p == nil || p.Type() != "parameter" {
			continue
		}
		name := rustParamName(p, w.src)
		if name == "" {
			continue
		}
		paramID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: 0, FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1, IsResolved: false}, w.em.Context)
		if _, ok := w.emittedParams[paramID]; !ok {
			w.emittedParams[paramID] = struct{}{}
			node := &basetypes.Node{
				ID: paramID, Kind: basetypes.KindParam, Name: name,
				FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1,
				EndLine: int(p.EndPoint().Row) + 1, Language: basetypes.LanguageRust,
				StartCol: 0, EndCol: 0,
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

func rsCallerReceiverLookup(callerID string, result *basetypes.ExtractionResult) string {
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

func (w *rsFlowWalker) walk(node *sitter.Node) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "let_declaration":
		w.handleRsLetDecl(node)
	case "assignment_expression":
		w.handleRsAssignment(node)
	case "call_expression":
		w.handleRsCall(node)
	case "return_expression":
		w.handleRsReturn(node)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		w.walk(node.NamedChild(i))
	}
}
