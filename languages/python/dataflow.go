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
	facts          *basetypes.FlowFactBuilder
}

func (h *PyHandler) emitPyDataflow(em *tsemitter.NodeEmitter, src []byte, mode pyFlowMode, facts *basetypes.FlowFactBuilder, candidates map[string]bool, functionBodies *langutils.FunctionBodyIndex) {
	filePath := em.FilePath
	result := em.Result
	root := em.Root
	if root == nil {
		return
	}
	funcRangeIndex := basetypes.BuildFuncRangeIndex(result)
	if functionBodies == nil {
		functionBodies = langutils.BuildFunctionBodyIndex(root, funcRangeIndex, "function_definition")
	}
	for _, ownerID := range functionBodies.Order {
		entry := functionBodies.ByID[ownerID]
		fn := entry.Declaration
		if mode == pyFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			continue
		}
		body := entry.Body
		if body == nil {
			continue
		}
		receiver := pyCallerReceiverTypeLookup(ownerID, result)
		walker := &pyFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: entry.StartLine,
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
	}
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
		paramID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: 0, FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1, StartCol: int(p.StartPoint().Column), Language: basetypes.LanguagePython, IsResolved: true}, w.em.ContextSnapshot())
		w.scope.bindings[name] = []string{paramID}
	}
}

func pyCallerReceiverTypeLookup(callerID string, result *basetypes.ExtractionResult) string {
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
