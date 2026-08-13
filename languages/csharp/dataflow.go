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
	csFlowReturnsTo
)

func newCSFlowScope() *csFlowScope {
	return &csFlowScope{
		bindings: map[string][]string{},
		types:    map[string]string{},
	}
}

type csFlowWalker struct {
	ownerID        string
	ownerStartLine int
	ownerReceiver  string
	filePath       string
	src            []byte
	scope          *csFlowScope
	em             *tsemitter.NodeEmitter
	fieldIndex     csharpFieldInfoIndex
	emittedLocals  map[string]struct{}
	mode           csFlowMode
	facts          *basetypes.FlowFactCache
}

func (h *CSharpHandler) emitCSDataflow(filePath string, src []byte, em *tsemitter.NodeEmitter, mode csFlowMode, facts *basetypes.FlowFactCache, candidates map[string]bool) {
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(em.Result)
	fieldIndex := buildCSharpFieldInfoIndex(em.Result)
	walkCSFunctions(root, funcRanges, func(fn *sitter.Node, ownerID string, startLine int) {
		if mode == csFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			return
		}
		body := fn.ChildByFieldName("body")
		if body == nil {
			return
		}
		receiver := csharpCallerReceiverType(ownerID, em.Result)
		walker := &csFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: startLine,
			ownerReceiver:  receiver,
			filePath:       filePath,
			src:            src,
			scope:          newCSFlowScope(),
			em:             em,
			fieldIndex:     fieldIndex,
			emittedLocals:  map[string]struct{}{},
			mode:           mode,
			facts:          facts,
		}
		walker.seedParams(fn)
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
	})
}

func walkCSFunctions(node *sitter.Node, ranges []funcRange, visit func(fn *sitter.Node, ownerID string, startLine int)) {
	var walk func(*sitter.Node)
	walk = func(n *sitter.Node) {
		if n == nil {
			return
		}
		if n.Type() == "method_declaration" || n.Type() == "constructor_declaration" {
			ownerID := findEnclosingFunc(ranges, int(n.StartPoint().Row)+1)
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
		paramID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: i, FilePath: w.filePath, StartLine: int(p.StartPoint().Row) + 1, IsResolved: false}, w.em.Context)
		w.ensureParamNode(paramID, name, int(p.StartPoint().Row)+1, int(p.StartPoint().Column))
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
