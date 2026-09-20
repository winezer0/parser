package cpp

import (
	"sync"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils/functions"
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
	facts          *basetypes.FlowFactBuilder
}

func (h *CppHandler) emitCppDataflow(em *tsemitter.NodeEmitter, src []byte, nsMap cppNamespaceMap, mode cppFlowMode, facts *basetypes.FlowFactBuilder, candidates map[string]bool, funcRanges *funcRange, localTypeEnvs map[string]cppTypeEnv, functionBodies *functions.FunctionBodyIndex) {
	filePath := em.FilePath
	root := em.Root
	if root == nil {
		return
	}
	if funcRanges == nil {
		funcRanges = buildFuncRanges(em.Result)
	}
	fieldIndex := h.buildCppFieldIndex(em.Result)
	if localTypeEnvs == nil {
		localTypeEnvs = buildCppLocalTypeEnvs(root, src, funcRanges)
	}
	if functionBodies == nil {
		functionBodies = functions.BuildFunctionBodyIndex(root, funcRanges, "function_definition")
	}
	for _, ownerID := range functionBodies.Order {
		entry, ok := functionBodies.ByID[ownerID]
		if !ok {
			continue
		}
		if mode == cppFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			continue
		}
		body := entry.Body
		if body == nil {
			continue
		}
		walker := &cppFlowWalker{
			ownerID:        ownerID,
			ownerStartLine: entry.StartLine,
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
		walker.seedParams(entry.Declaration)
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
	}
}

func walkCppFunctions(node *sitter.Node, ranges *funcRange, visit func(fn *sitter.Node, ownerID string)) {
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
		paramID := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: basetypes.ParameterIndexFromZeroBased(pos), FilePath: w.filePath, StartLine: int(param.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column), IsResolved: false})
		pos++
		w.ensureParamNode(paramID, name, int(param.StartPoint().Row)+1, basetypes.SourceColumnFromTreeSitterColumn(param.StartPoint().Column))
		w.scope.bindings[name] = []string{paramID}
		if typeName := cppDeclarationTypeName(param, w.src); typeName != "" {
			w.scope.types[name] = typeName
		}
	}
}

func (h *CppHandler) findCppOwnerReceiver(result *basetypes.ExtractionResult, ownerID string) string {
	if result == nil {
		return ""
	}
	if result.FileFactIndex != nil {
		return result.FileFactIndex.Receiver(ownerID)
	}
	for _, node := range result.Nodes {
		if node == nil {
			continue
		}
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
