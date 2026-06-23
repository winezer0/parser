package rust

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	sitter "github.com/winezer0/parser/tsitter"
)

type rsFlowScope struct {
	bindings map[string][]string
}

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
	result         *basetypes.ExtractionResult
	emittedLocals  map[string]struct{}
	emittedParams  map[string]struct{}
}

func emitRsDataflow(em *basetypes.NodeEmitter, root *sitter.Node, src []byte) {
	filePath := em.FilePath
	result := em.Result
	if root == nil {
		return
	}
	funcRanges := langutils.BuildFuncRanges(result)
	walkRsFunctions(root, funcRanges, func(fn *sitter.Node, ownerID string, startLine int) {
		body := fn.ChildByFieldName("body")
		if body == nil {
			return
		}
		receiver := rsCallerReceiverLookup(ownerID, result)
		walker := &rsFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: startLine,
			ownerReceiver:  receiver,
			filePath:       filePath,
			src:            src,
			scope:          newRsFlowScope(),
			result:         result,
			emittedLocals:  map[string]struct{}{},
			emittedParams:  map[string]struct{}{},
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
		paramID := string(basetypes.MakeToNodePARAM(w.ownerID, name, 0).ToNodeID())
		if _, ok := w.emittedParams[paramID]; !ok {
			w.emittedParams[paramID] = struct{}{}
			w.result.Nodes = append(w.result.Nodes, &basetypes.Node{
				ID: basetypes.NodeString(paramID), Kind: basetypes.KindParam, Name: name,
				FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1,
				EndLine: int(p.EndPoint().Row) + 1, Language: basetypes.LanguageRust,
			})
			w.result.Edges = append(w.result.Edges, &basetypes.Edge{
				From: basetypes.NodeString(paramID), To: basetypes.NodeString(w.ownerID),
				Kind: basetypes.EdgeMemberOf, SourceFile: w.filePath, Line: int(p.StartPoint().Row) + 1,
			})
		}
		w.scope.bindings[name] = []string{paramID}
	}
}

func rsCallerReceiverLookup(callerID string, result *basetypes.ExtractionResult) string {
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
