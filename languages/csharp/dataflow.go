package csharp

import (
	"sync"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/csharp"
)

var (
	qCSDataflowOnce sync.Once
	qCSDataflow     *prequery.PreparedQuery
)

// getCSQDataflow returns the cached data flow query instance
func getCSQDataflow() *prequery.PreparedQuery {
	qCSDataflowOnce.Do(func() {
		qCSDataflow = prequery.MustPreparedQuery(qCSharpDataflow, csharp.GetLanguage())
	})
	return qCSDataflow
}

type csFlowScope struct {
	bindings map[string][]string
	types    map[string]string
}

type csFlowMode uint8

const (
	csFlowFull csFlowMode = iota
	csFlowBase
)

func newCSFlowScope() *csFlowScope {
	return &csFlowScope{
		bindings: map[string][]string{},
		types:    map[string]string{},
	}
}

type csFlowWalker struct {
	ownerID         string
	ownerStartLine  int
	ownerReceiver   string
	filePath        string
	src             []byte
	scope           *csFlowScope
	em              *tsemitter.NodeEmitter
	fieldIndex      csharpFieldInfoIndex
	methodInfoIndex csharpMethodInfoIndex
	emittedLocals   map[string]struct{}
	mode            csFlowMode
	facts           *basetypes.FlowFactBuilder
}

func (h *CSharpHandler) emitCSDataflow(filePath string, src []byte, em *tsemitter.NodeEmitter, mode csFlowMode, facts *basetypes.FlowFactBuilder, candidates map[string]bool, functionBodies csharpFunctionBodyIndex, methodInfoIndex csharpMethodInfoIndex) {
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(em.Result)
	if functionBodies == nil {
		functionBodies = buildCSharpFunctionBodyIndex(root, funcRanges, em.Result, src)
	}
	fieldIndex := buildCSharpFieldInfoIndex(em.Result)
	if methodInfoIndex == nil {
		methodInfoIndex = buildCSharpMethodInfoIndex(em.Result)
	}
	for _, r := range funcRanges.Ranges() {
		entry, ok := functionBodies[r.ID]
		if !ok {
			continue
		}
		ownerID := r.ID
		startLine := r.StartLine
		if mode == csFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			continue
		}
		body := entry.body
		if body == nil {
			continue
		}
		receiver := csharpCallerReceiverType(ownerID, em.Result)
		walker := &csFlowWalker{
			ownerID:         ownerID,
			ownerStartLine:  startLine,
			ownerReceiver:   receiver,
			filePath:        filePath,
			src:             src,
			scope:           newCSFlowScope(),
			em:              em,
			fieldIndex:      fieldIndex,
			methodInfoIndex: methodInfoIndex,
			emittedLocals:   map[string]struct{}{},
			mode:            mode,
			facts:           facts,
		}
		walker.seedParams(entry.declaration)
		// Use precompiled queries instead of manual AST traversal
		q := getCSQDataflow()
		prequery.EachMatch(q, body, src, func(m prequery.QueryResult) {
			switch {
			case m.Captures["flow.decl"] != nil:
				walker.handleLocalDecl(m.Captures["flow.decl"].Node)
			case m.Captures["flow.assign"] != nil:
				walker.handleAssignment(m.Captures["flow.assign"].Node)
			case m.Captures["flow.call"] != nil:
				walker.handleCall(m.Captures["flow.call"].Node)
			case m.Captures["flow.ret"] != nil:
				walker.handleReturn(m.Captures["flow.ret"].Node)
			case m.Captures["flow.field"] != nil:
				walker.handleMemberRead(m.Captures["flow.field"].Node)
			}
		})
	}
}

func (w *csFlowWalker) seedParams(fn *sitter.Node) {
	params := fn.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	for i := 0; i < int(params.NamedChildCount()); i++ {
		p := params.NamedChild(i)
		if p == nil {
			continue
		}
		nameNode := p.ChildByFieldName("name")
		if nameNode == nil {
			for j := 0; j < int(p.NamedChildCount()); j++ {
				c := p.NamedChild(j)
				if c != nil && c.Type() == "identifier" {
					nameNode = c
					break
				}
			}
		}
		if nameNode == nil {
			continue
		}
		name := nameNode.Content(w.src)
		if name == "" {
			continue
		}
		paramID := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(p.StartPoint().Column), IsResolved: false})
		w.ensureParamNode(paramID, name, int(p.StartPoint().Row)+1, basetypes.SourceColumnFromTreeSitterColumn(p.StartPoint().Column))
		w.scope.bindings[name] = []string{paramID}
		typeName := csParamTypeName(p, w.src)
		if typeName != "" {
			w.scope.types[name] = typeName
		}
	}
}

func csParamTypeName(param *sitter.Node, src []byte) string {
	if ty := param.ChildByFieldName("type"); ty != nil {
		return normalizeCSharpTypeName(ty.Content(src))
	}
	return ""
}
