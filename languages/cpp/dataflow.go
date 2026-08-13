package cpp

import (
	"sync"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/cpp"
)

var (
	qCppDfOnce sync.Once
	qCppDf     *prequery.PreparedQuery
)

// getCppQDataflow returns the cached dataflow query instance
func getCppQDataflow() *prequery.PreparedQuery {
	qCppDfOnce.Do(func() {
		qCppDf = prequery.MustPreparedQuery(qCppDataflow, cpp.GetLanguage())
	})
	return qCppDf
}

type cppFlowScope struct {
	bindings map[string][]string
	types    map[string]string
}

type cppFlowMode uint8

const (
	cppFlowFull cppFlowMode = iota
	cppFlowBase
	cppFlowReturnsTo
)

func newCppFlowScope() *cppFlowScope {
	return &cppFlowScope{
		bindings: map[string][]string{},
		types:    map[string]string{},
	}
}

type cppFlowWalker struct {
	ownerID        string
	ownerStartLine int
	ownerReceiver  string
	filePath       string
	src            []byte
	scope          *cppFlowScope
	em             *tsemitter.NodeEmitter
	fieldIndex     map[string]cppFieldInfo
	emittedLocals  map[string]struct{}
	localTypeEnv   cppTypeEnv
	mode           cppFlowMode
	facts          *basetypes.FlowFactCache
}

func (h *CppHandler) emitCppDataflow(em *tsemitter.NodeEmitter, src []byte, nsMap cppNamespaceMap, mode cppFlowMode, facts *basetypes.FlowFactCache, candidates map[string]bool) {
	filePath := em.FilePath
	root := em.Root
	if root == nil {
		return
	}
	funcRanges := buildFuncRanges(em.Result)
	fieldIndex := h.buildCppFieldIndex(em.Result)
	localTypeEnvs := buildCppLocalTypeEnvs(root, src, funcRanges)
	walkCppFunctions(root, funcRanges, func(fn *sitter.Node, ownerID string) {
		if mode == cppFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			return
		}
		body := fn.ChildByFieldName("body")
		if body == nil {
			return
		}
		walker := &cppFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: int(fn.StartPoint().Row) + 1,
			ownerReceiver:  h.findCppOwnerReceiver(em.Result, ownerID),
			filePath:       filePath,
			src:            src,
			scope:          newCppFlowScope(),
			em:             em,
			fieldIndex:     fieldIndex,
			emittedLocals:  map[string]struct{}{},
			localTypeEnv:   localTypeEnvs[ownerID],
			mode:           mode,
			facts:          facts,
		}
		walker.seedParams(fn)
		// Use precompiled query instead of manual AST traversal
		q := getCppQDataflow()
		prequery.EachMatch(q, body, src, func(m prequery.QueryResult) {
			switch {
			case m.Captures["flow.decl"] != nil:
				walker.handleDeclaration(m.Captures["flow.decl"].Node)
			case m.Captures["flow.assign"] != nil:
				walker.handleAssignment(m.Captures["flow.assign"].Node)
			case m.Captures["flow.call"] != nil:
				walker.handleCall(m.Captures["flow.call"].Node)
			case m.Captures["flow.field"] != nil:
				walker.handleMemberRead(m.Captures["flow.field"].Node)
			case m.Captures["flow.ret"] != nil:
				walker.handleReturnStatement(m.Captures["flow.ret"].Node)
			case m.Captures["flow.update"] != nil:
				walker.handleUpdateExpression(m.Captures["flow.update"].Node)
			}
		})
	})
}

func walkCppFunctions(node *sitter.Node, ranges []funcRange, visit func(fn *sitter.Node, ownerID string)) {
	if node == nil {
		return
	}
	if node.Type() == "function_definition" {
		ownerID := findEnclosingFunc(ranges, int(node.StartPoint().Row)+1)
		if ownerID != "" {
			visit(node, ownerID)
		}
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		walkCppFunctions(node.NamedChild(i), ranges, visit)
	}
}

func (w *cppFlowWalker) seedParams(fn *sitter.Node) {
	declarator := fn.ChildByFieldName("declarator")
	if declarator == nil {
		return
	}
	paramsNode := cppFindParametersNode(declarator)
	if paramsNode == nil {
		return
	}
	pos := 0
	for i := 0; i < int(paramsNode.NamedChildCount()); i++ {
		param := paramsNode.NamedChild(i)
		if param == nil || param.Type() != "parameter_declaration" {
			continue
		}
		if cppParameterIsVoid(param, w.src) {
			continue
		}
		name := cppParameterName(param, w.src)
		if name == "" {
			pos++
			continue
		}
		paramID := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: pos, FilePath: w.filePath, StartLine: int(param.StartPoint().Row) + 1, IsResolved: false}, w.em.Context)
		pos++
		w.ensureParamNode(paramID, name, int(param.StartPoint().Row)+1, int(param.StartPoint().Column))
		w.scope.bindings[name] = []string{paramID}
		if typeName := cppDeclarationTypeName(param, w.src); typeName != "" {
			w.scope.types[name] = typeName
		}
	}
}

func (h *CppHandler) findCppOwnerReceiver(result *basetypes.ExtractionResult, ownerID string) string {
	for _, node := range result.Nodes {
		if node.ID != ownerID {
			continue
		}
		if r, ok := node.Meta[basetypes.MetaReceiver].(string); ok {
			return r
		}
		return ""
	}
	return ""
}
