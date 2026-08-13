package python

import (
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

type pyFlowScope struct {
	bindings map[string][]string
}

type pyFlowMode uint8

const (
	pyFlowFull pyFlowMode = iota
	pyFlowBase
	pyFlowReturnsTo
)

func newPyFlowScope() *pyFlowScope {
	return &pyFlowScope{bindings: map[string][]string{}}
}

type pyFlowWalker struct {
	ownerID        string
	ownerStartLine int
	ownerReceiver  string
	filePath       string
	src            []byte
	scope          *pyFlowScope
	em             *tsemitter.NodeEmitter
	emittedLocals  map[string]struct{}
	mode           pyFlowMode
	facts          *basetypes.FlowFactCache
}

func (h *PyHandler) emitPyDataflow(em *tsemitter.NodeEmitter, src []byte, mode pyFlowMode, facts *basetypes.FlowFactCache, candidates map[string]bool) {
	filePath := em.FilePath
	result := em.Result
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := langutils.BuildFuncRanges(result)
	walkPyFunctions(root, funcRanges, func(fn *sitter.Node, ownerID string, startLine int) {
		if mode == pyFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			return
		}
		body := fn.ChildByFieldName("body")
		if body == nil {
			return
		}
		receiver := pyCallerReceiverTypeLookup(ownerID, result)
		walker := &pyFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: startLine,
			ownerReceiver:  receiver,
			filePath:       filePath,
			src:            src,
			scope:          newPyFlowScope(),
			em:             em,
			emittedLocals:  map[string]struct{}{},
			mode:           mode,
			facts:          facts,
		}
		walker.seedParams(fn)
		walker.walk(body)
	})
}

func walkPyFunctions(node *sitter.Node, ranges []langutils.FuncRange, visit func(fn *sitter.Node, ownerID string, startLine int)) {
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		if n.Type() == "function_definition" {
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

func (w *pyFlowWalker) seedParams(fn *sitter.Node) {
	params := fn.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		p := params.NamedChild(i)
		if p == nil {
			continue
		}
		name := extractPyParamName(p, w.src)
		if name == "" || name == "self" || name == "cls" || name == "_" {
			continue
		}
		paramID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: 0, FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1, StartCol: int(p.StartPoint().Column), Language: basetypes.LanguagePython, IsResolved: true}, w.em.Context)
		w.scope.bindings[name] = []string{paramID}
	}
}

func pyCallerReceiverTypeLookup(callerID string, result *basetypes.ExtractionResult) string {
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

func (w *pyFlowWalker) walk(node *sitter.Node) {
	if node == nil {
		return
	}
	switch node.Type() {
	case "assignment":
		w.handleAssignment(node)
	case "call":
		w.handleCall(node)
	case "return_statement":
		w.handleReturn(node)
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		w.walk(node.NamedChild(i))
	}
}
