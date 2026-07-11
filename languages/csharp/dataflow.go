package csharp

import (
	"sync"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	sitter "github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/csharp"
)

var (
	qCSDataflowOnce sync.Once
	qCSDataflow     *prequery.PreparedQuery
)

// getCSQDataflow 返回缓存的数据流查询实例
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
	result         *basetypes.ExtractionResult
	fieldIndex     csharpFieldInfoIndex
	emittedLocals  map[string]struct{}
}

func (h *CSharpHandler) emitCSDataflow(root *sitter.Node, filePath string, src []byte, result *basetypes.ExtractionResult) {
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(result)
	fieldIndex := buildCSharpFieldInfoIndex(result)
	walkCSFunctions(root, funcRanges, func(fn *sitter.Node, ownerID string, startLine int) {
		body := fn.ChildByFieldName("body")
		if body == nil {
			return
		}
		receiver := csharpCallerReceiverType(ownerID, result)
		walker := &csFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: startLine,
			ownerReceiver:  receiver,
			filePath:       filePath,
			src:            src,
			scope:          newCSFlowScope(),
			result:         result,
			fieldIndex:     fieldIndex,
			emittedLocals:  map[string]struct{}{},
		}
		walker.seedParams(fn)
		// 使用预编译查询替代手动 AST 遍历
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
		paramID := basetypes.MakeToNodePARAM(name, i, w.filePath, int(p.StartPoint().Row)+1).ToNodeID()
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
