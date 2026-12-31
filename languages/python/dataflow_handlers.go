package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *pyFlowWalker) handleAssignment(node *sitter.Node) {
	if node.Type() != "assignment" {
		return
	}
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	if access, ok := w.attributeLocation(left); ok {
		w.writeLocationValue(access, right)
		return
	}
	if left.Type() == "identifier" {
		name := strings.TrimSpace(left.Content(w.src))
		if name == "" || name == "_" {
			return
		}
		line := int(left.StartPoint().Row) + 1
		var localID string
		if ids, ok := w.scope.bindings[name]; w.controlDepth > 0 && ok && len(ids) > 0 {
			localID = ids[0]
		} else {
			localID = w.ensureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column))
		}
		var sources []string
		if pyUnderlyingCallExpression(right) == nil {
			sources = w.flowSources(right)
		}
		for _, srcID := range sources {
			w.emitPyAssignment(srcID, localID, left)
		}
		w.recordPyCallResult(right, localID, line)
		w.bindLocationObject(localID, right)
		w.scope.bindings[name] = []string{localID}
		return
	}
	if left.Type() == "attribute" {
		objNode := left.ChildByFieldName("object")
		attrNode := left.ChildByFieldName("attribute")
		if objNode != nil && attrNode != nil {
			objText := strings.TrimSpace(objNode.Content(w.src))
			attrText := strings.TrimSpace(attrNode.Content(w.src))
			if objText != "" && attrText != "" {
				line := int(left.StartPoint().Row) + 1
				// EdgeWrites is now emitted by emitPythonWrites in reads.go.
				// Dataflow only tracks value flow here.
				for _, srcID := range w.flowSources(right) {
					w.emitValueFlow(srcID, w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindField, Name: attrText, TypeName: objText, IsResolved: false}), line, basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column))
				}
			}
		}
	}
}

func (w *pyFlowWalker) handleCall(node *sitter.Node) {
	if node.Type() != "call" {
		return
	}
	fn := node.ChildByFieldName("function")
	if fn == nil {
		return
	}
	callee := w.pyCallExprTarget(node)
	if callee == "" {
		return
	}
	calleeNode := w.pyCallEndpoint(node)
	calleeTo := w.em.ToNodeID(calleeNode)
	w.refinePyCallReceiver(node)
	line := int(node.StartPoint().Row) + 1
	if w.mode == pyFlowFull && w.facts != nil && w.facts.HasBaseCompleteCall(w.ownerID, calleeTo, line) {
		return
	}
	argList := node.ChildByFieldName("arguments")
	if argList == nil {
		return
	}
	// Semantic classification.
	cs := classifyPythonCall(fn, w.src)
	queryKey := cs.queryKey
	if cs.category != "" && queryKey == "" && argList.NamedChildCount() > 0 {
		if first := argList.NamedChild(0); first != nil {
			txt := strings.Trim(first.Content(w.src), `'"`)
			if txt != "" && first.Type() == "string" {
				queryKey = txt
			}
		}
	}
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeTo, CalleeNode: calleeNode, CallLine: line, CallCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), BaseComplete: true}
	fact.CallSiteID, fact.OccurrenceID = w.em.InvocationIdentity(fact.Caller, fact.CalleeNode, node)
	fact.Semantic = basetypes.FlowSemanticFact{Category: cs.category, Helper: cs.helper, QueryKey: queryKey}
	positional := 0
	unknownPosition := false
	arguments, exact := pyLiteralArguments(node)
	if !exact {
		arguments = nil
		for i := 0; i < int(argList.NamedChildCount()); i++ {
			arguments = append(arguments, argList.NamedChild(i))
		}
	}
	for _, arg := range arguments {
		if arg == nil {
			continue
		}
		if arg.Inner().IsExtra() {
			continue
		}
		position := 0
		argumentName := ""
		switch arg.Type() {
		case "keyword_argument":
			if name := arg.ChildByFieldName("name"); name != nil {
				argumentName = name.Content(w.src)
			}
			arg = arg.ChildByFieldName("value")
		case "list_splat", "splat_argument", "dictionary_splat", "dictionary_splat_argument":
			unknownPosition = true
			arg = arg.NamedChild(0)
		default:
			if !unknownPosition {
				position = basetypes.ParameterIndexFromZeroBased(positional)
				positional++
			}
		}
		for _, srcID := range w.flowSources(arg) {
			meta := map[string]any{basetypes.MetaArgIndex: position, basetypes.MetaCallerCallable: w.ownerID,
				basetypes.MetaCallSiteID: fact.CallSiteID, basetypes.MetaOccurrenceID: fact.OccurrenceID}
			if argumentName != "" {
				meta[basetypes.MetaArgumentName] = argumentName
			}
			if cs.category != "" {
				meta[basetypes.MetaSemanticCategory] = cs.category
				meta[basetypes.MetaHelper] = cs.helper
				if queryKey != "" {
					meta[basetypes.MetaQueryKey] = queryKey
				}
			}
			if w.mode == pyFlowBase {
				fact.ArgumentFacts = append(fact.ArgumentFacts, basetypes.CallArgumentFact{Source: srcID, Position: position, Meta: meta})
				continue
			}
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: srcID, To: fact.CalleeNode, Kind: basetypes.EdgeArgOf,
				SourceFile: w.filePath, Line: line, SourceCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), Meta: meta,
			}))
		}
		if w.mode == pyFlowBase && len(w.flowSources(arg)) == 0 && !isPyBaseSource(arg) {
			fact.BaseComplete = false
		}
	}
	if w.mode == pyFlowBase && w.facts != nil {
		w.facts.AddCall(fact)
	}
}

func (w *pyFlowWalker) handleReturn(node *sitter.Node) {
	if node.Type() != "return_statement" {
		return
	}
	var expr *sitter.Node
	for i := 0; i < int(node.NamedChildCount()); i++ {
		c := node.NamedChild(i)
		if c != nil {
			expr = c
			break
		}
	}
	if expr == nil {
		return
	}
	w.emitPyReturnSources(expr)
}

// emitPyReturnSources emits explicit or expression-bodied callable returns.
func (w *pyFlowWalker) emitPyReturnSources(expr *sitter.Node) {
	if expr == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(expr.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(expr.StartPoint().Column)
	if pyUnderlyingCallExpression(expr) != nil {
		w.recordPyCallResult(expr, w.ownerID, line)
		return
	}
	sources := w.flowSources(expr)
	for _, srcID := range sources {
		if srcID == "" {
			continue
		}
		kind := basetypes.EdgeValueFlow
		if w.mode == pyFlowBase {
			if w.facts != nil {
				w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, SourceCol: col, Kind: kind})
			}
			continue
		}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
			From: srcID, To: w.em.Result.EndpointIdentity(w.ownerID), Kind: kind,
			SourceFile: w.filePath, Line: line, SourceCol: col, Meta: map[string]any{basetypes.MetaCallerCallable: w.ownerID},
		}))
	}
}
