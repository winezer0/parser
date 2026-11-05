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
	locations       *tsemitter.LocationValues
	arrayObjects    map[string]bool
	expressions     csharpExpressionContext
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

func (w *csFlowWalker) csFlowCallTarget(node *sitter.Node) basetypes.ToNode {
	if context, production := w.lexicalContext(); production {
		call := buildCSharpDeferredCall(node, w.src)
		call.node = node
		call.argCount = csharpArgumentArity(node)
		target, _, _ := context.callTarget(call)
		return target
	}
	callee := csCallTarget(node, w.src)
	if callee.Name == "" {
		return basetypes.ToNode{}
	}
	callArity := csharpArgumentArity(node)
	function := node.ChildByFieldName("function")
	if receiverNode, _ := csharpCallMemberParts(function); receiverNode != nil {
		receiverType := w.resolveExprType(receiverNode)
		if receiverType != "" {
			if methodID := findCSharpMethodNodeIDForArity(w.em.Result, receiverType, callee.Name, callArity); methodID != "" {
				return basetypes.ToNode{ID: methodID, IsResolved: true, ArgCount: callArity}
			}
			return basetypes.ToNode{NodeKind: basetypes.KindMethod, TypeName: receiverType, Method: callee.Name, Language: basetypes.LanguageCSharp, IsResolved: false, ArgCount: callArity}
		}
	}
	return basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee.Name, Language: basetypes.LanguageCSharp, IsResolved: false, ArgCount: callArity}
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
	for _, ownerID := range csharpBodyOwners(functionBodies) {
		entry, ok := functionBodies[ownerID]
		if !ok {
			continue
		}
		startLine := entry.startLine
		if mode == csFlowFull && len(candidates) > 0 && !candidates[ownerID] {
			continue
		}
		body := entry.body
		if body == nil {
			continue
		}
		receiver := csharpCallerReceiverType(ownerID, em.Result)
		walker := &csFlowWalker{
			expressions:     newCSharpExpressionContext(src, em.Result, em.Root),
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
			matchNode := csharpDataflowMatchNode(m)
			if matchNode == nil || csharpOwnerIDAt(matchNode, functionBodies, funcRanges) != ownerID {
				return
			}
			switch {
			case m.Captures["flow.decl"] != nil:
				walker.handleLocalDecl(matchNode)
			case m.Captures["flow.assign"] != nil:
				walker.handleAssignment(matchNode)
			case m.Captures["flow.call"] != nil:
				walker.handleCall(matchNode)
			case m.Captures["flow.ret"] != nil:
				walker.handleReturn(matchNode)
			case m.Captures["flow.field"] != nil:
				walker.handleMemberRead(matchNode)
			}
		})
		if entry.declaration.Type() == csFlowLambdaExpression && body.Type() != csFlowBlock {
			walker.emitCSReturnExpression(body)
		}
	}
}

const (
	csFlowLambdaExpression = "lambda_expression"
	csFlowBlock            = "block"
)

func (w *csFlowWalker) seedParams(fn *sitter.Node) {
	params := fn.ChildByFieldName("parameters")
	if params == nil {
		return
	}
	for _, p := range csharpParameterNodes(fn) {
		nameNode := csharpParameterName(p)
		if nameNode == nil {
			continue
		}
		name := nameNode.Content(w.src)
		if name == "" {
			continue
		}
		location := csharpParameterSource(p)
		paramID := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindParam, Name: name, FilePath: w.filePath, StartLine: int(location.StartPoint().Row) + 1, StartCol: basetypes.SourceColumnFromTreeSitterColumn(location.StartPoint().Column), IsResolved: false})
		w.ensureParamNode(paramID, name, int(location.StartPoint().Row)+1, basetypes.SourceColumnFromTreeSitterColumn(location.StartPoint().Column))
		w.scope.bindings[w.declarationFlowKey(nameNode, name)] = []string{paramID}
		if typeNode := p.ChildByFieldName("type"); typeNode != nil && typeNode.Type() == "array_type" {
			w.recordArrayObject(paramID)
		}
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

// csharpDataflowMatchNode returns the syntax occurrence captured by one flow query match.
func csharpDataflowMatchNode(m prequery.QueryResult) *sitter.Node {
	for _, name := range []string{"flow.decl", "flow.assign", "flow.call", "flow.ret", "flow.field"} {
		if capture := m.Captures[name]; capture != nil {
			return capture.Node
		}
	}
	return nil
}
