package golang

import (
	"github.com/winezer0/parser/basetypes"
	sitter "github.com/winezer0/parser/tsitter"
)

// goFlowScope 跟踪函数体内每个命名绑定的最新源 ID
type goFlowScope struct {
	bindings map[string][]string
}

func newGoFlowScope() *goFlowScope {
	return &goFlowScope{bindings: map[string][]string{}}
}

// goFlowWalker 携带每个函数的数据流发射所需状态
type goFlowWalker struct {
	handler        *GoHandler
	ownerID        string
	ownerStartLine int
	filePath       string
	src            []byte
	scope          *goFlowScope
	result         *basetypes.ExtractionResult
	emittedLocals  map[string]struct{}
	imports        map[string]string
	topLevelFuncs  map[string]struct{}
}

// emitGoDataflow 发射 CPG-lite 数据流原语：EdgeValueFlow, EdgeArgOf, EdgeReturnsTo
func (h *GoHandler) emitGoDataflow(ownerID string, ownerStartLine int, body *sitter.Node, paramsByName map[string]string, imports map[string]string, topLevelFuncs map[string]struct{}, src []byte, em *basetypes.NodeEmitter) {
	if body == nil {
		return
	}
	scope := newGoFlowScope()
	for name := range paramsByName {
		if name == "" || name == "_" {
			continue
		}
		paramID := goParamNodeID(name, 0, em.FilePath, ownerStartLine)
		scope.bindings[name] = []string{paramID}
	}
	walker := &goFlowWalker{
		handler:        h,
		ownerID:        ownerID,
		ownerStartLine: ownerStartLine,
		filePath:       em.FilePath,
		src:            src,
		scope:          scope,
		result:         em.Result,
		emittedLocals:  map[string]struct{}{},
		imports:        imports,
		topLevelFuncs:  topLevelFuncs,
	}
	walker.walk(body)
}
