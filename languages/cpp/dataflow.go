package cpp

import (
	"sync"

	"github.com/winezer0/parser/basetypes"
	cpplexical "github.com/winezer0/parser/languages/cpp/lexical"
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
	bindings map[basetypes.LexicalPosition][]string
}

type cppCallSiteKey struct {
	owner string
	line  int
	col   int
}

type cppFlowMode uint8

const (
	cppFlowFull cppFlowMode = iota
	cppFlowBase
)

func newCppFlowScope() *cppFlowScope {
	return &cppFlowScope{
		bindings: map[basetypes.LexicalPosition][]string{},
	}
}

type cppFlowWalker struct {
	locations      *tsemitter.LocationValues
	locationKinds  map[string]cppLocationKind
	arrayObjects   map[string]bool
	ownerID        string
	ownerStartLine int
	ownerReceiver  string
	filePath       string
	src            []byte
	scope          *cppFlowScope
	em             *tsemitter.NodeEmitter
	fieldIndex     map[string]cppFieldInfo
	callTargets    map[cppCallSiteKey]string
	emittedLocals  map[string]struct{}
	declarations   *cppDeclarationContext
	mode           cppFlowMode
	facts          *basetypes.FlowFactBuilder
}

// cppFlowInput groups the flow stage and the shared extraction state.
type cppFlowInput struct {
	mode       cppFlowMode
	facts      *basetypes.FlowFactBuilder
	candidates map[string]bool
	state      *cppHandlerContext
}

// emitCppDataflow projects value sources using one lexical extraction context.
func (h *CppHandler) emitCppDataflow(em *tsemitter.NodeEmitter, src []byte, input cppFlowInput) {
	mode, facts, candidates := input.mode, input.facts, input.candidates
	funcRanges, declarations, functionBodies := input.state.funcRanges, input.state.declarations, input.state.functionBodies
	filePath := em.FilePath
	root := em.Root
	if root == nil {
		return
	}
	if funcRanges == nil {
		funcRanges = buildFuncRanges(em.Result)
	}
	fieldIndex := h.buildCppFieldIndex(em.Result)
	callTargets := cppStructuralCallTargets(em.Result)
	if functionBodies == nil {
		functionBodies = buildCppFunctionBodies(root, em.Result)
	}
	for _, ownerID := range functionBodies.Order {
		entry, ok := functionBodies.ByID[ownerID]
		if !ok {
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
			callTargets:    callTargets,
			emittedLocals:  map[string]struct{}{},
			declarations:   declarations,
			mode:           mode,
			facts:          facts,
		}
		walker.seedParams(entry.Declaration)
		if mode != cppFlowFull || len(candidates) == 0 || candidates[ownerID] {
			walkCppFlowBody(walker, body, entry.Declaration)
		}
		walkCppLambdaFlows(walker, body, functionBodies, candidates)
	}
}

// cppStructuralCallTargets indexes unambiguous call targets by exact invocation position.
func cppStructuralCallTargets(result *basetypes.ExtractionResult) map[cppCallSiteKey]string {
	targets := make(map[cppCallSiteKey]string)
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.To == "" {
			continue
		}
		key := cppCallSiteKey{owner: edge.From, line: edge.Line, col: edge.SourceCol}
		if existing, ok := targets[key]; ok && existing != edge.To {
			targets[key] = ""
			continue
		}
		if _, conflicted := targets[key]; !conflicted {
			targets[key] = edge.To
		}
	}
	return targets
}

// walkCppLambdaFlows processes nested lambdas using their own callable identities.
func walkCppLambdaFlows(parent *cppFlowWalker, body *sitter.Node, owners *functions.FunctionBodyIndex, candidates map[string]bool) {
	walkCppNodes(body, func(lambda *sitter.Node) bool {
		if lambda.Type() == "function_definition" {
			return false
		}
		if lambda.Type() != "lambda_expression" {
			return true
		}
		lambdaBody := lambda.ChildByFieldName("body")
		if lambdaBody == nil {
			return false
		}
		closureID := cppFactOwnerIDAt(lambda, owners, parent.em.Result)
		if closureID == "" {
			return false
		}
		walker := *parent
		walker.ownerID = closureID
		walker.ownerStartLine = int(lambda.StartPoint().Row) + 1
		walker.scope = newCppFlowScope()
		walker.emittedLocals = map[string]struct{}{}
		for declaration, binding := range parent.scope.bindings {
			walker.scope.bindings[declaration] = append([]string(nil), binding...)
		}
		walker.seedCaptures(lambda)
		walker.seedParams(lambda)
		if walker.mode != cppFlowFull || len(candidates) == 0 || candidates[closureID] {
			walkCppFlowBody(&walker, lambdaBody, lambda)
		}
		walkCppLambdaFlows(&walker, lambdaBody, owners, candidates)
		return false
	})
}

// walkCppFlowBody processes facts from only the requested callable body.
func walkCppFlowBody(walker *cppFlowWalker, body, callable *sitter.Node) {
	prequery.EachMatch(getCppQDataflow(), body, walker.src, func(m prequery.QueryResult) {
		for _, capture := range m.Captures {
			if capture != nil && cppInsideNestedCallable(capture.Node, callable) {
				return
			}
		}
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

// cppInsideNestedCallable reports when a fact belongs to a nested callable.
func cppInsideNestedCallable(node, callable *sitter.Node) bool {
	for current := node; current != nil; current = current.Parent() {
		if current.Equal(callable) {
			return false
		}
		if current.Type() == "lambda_expression" || current.Type() == "function_definition" {
			return true
		}
	}
	return false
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
		if !cppIsValueParameter(param) {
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
		token := cpplexical.DeclaratorIdentifier(param.ChildByFieldName("declarator"))
		if token == nil {
			continue
		}
		at := cpplexical.Position(token)
		position := basetypes.ParameterIndexFromZeroBased(pos)
		paramID := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, PosIndex: position, FilePath: w.filePath, StartLine: at.Line, StartCol: at.Column, IsResolved: false})
		pos++
		w.ensureParamNode(paramID, name, at.Line, at.Column, position)
		w.scope.bindings[at] = []string{paramID}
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
