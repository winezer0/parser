package golang

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/modelutils/valueflow"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// bindLocal computes the canonical local binding ID, registers it with the scope, and emits the KindLocal node when first seen
// col is the one-based identifier column at the declaration or assignment occurrence.
func (w *goFlowWalker) bindLocal(name string, line int, col int) string {
	id := w.localID(name, line, col)
	storage := w.storageKeyAt(name, basetypes.LexicalPosition{Line: line, Column: col})
	if emittedID, ok := w.emittedLocals[id]; ok {
		// Replayed spawned closures have fresh bindings but share emitted nodes.
		w.scope.bindings[storage] = []string{emittedID}
		return emittedID
	}
	localKey := id
	node := w.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		Kind: basetypes.KindLocal, Name: name,
		FilePath: w.filePath, StartLine: line, StartCol: col, EndLine: line, EndCol: col + len(name), Language: basetypes.LanguageGo,
	})
	id = node.ID
	w.emittedLocals[localKey] = id
	w.scope.bindings[storage] = []string{id}
	w.em.Result.AddNode(node)
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: id, To: w.em.Result.EndpointIdentity(w.ownerID), Kind: basetypes.EdgeMemberOf,
		SourceFile: w.filePath, Line: line, Origin: basetypes.OriginASTResolved,
	}))
	return id
}

// localID returns the locally bound synthetic ID, passing in the column number to generate a precise ID
func (w *goFlowWalker) localID(name string, line int, col int) string {
	return w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, FilePath: w.filePath, StartCol: col, IsResolved: false})
}

// walk traverses AST nodes
func (w *goFlowWalker) walk(n *sitter.Node) {
	if n == nil {
		return
	}
	switch n.Type() {
	case "go_statement":
		w.walkSpawn(n)
		return
	case "if_statement", goControlLoop, "expression_switch_statement", "type_switch_statement":
		w.walkConditional(n)
		return
	case "func_literal":
		return
	case "short_var_declaration":
		w.handleShortVarDecl(n)
		return
	case "var_spec":
		w.handleVarSpec(n)
		return
	case "assignment_statement":
		w.handleAssignment(n)
		return
	case "return_statement":
		w.handleReturn(n)
		return
	case "range_clause":
		w.handleRangeClause(n)
		return
	case "call_expression":
		w.handleCall(n, nil, true)
		return
	case "type_conversion_expression":
		if w.isGenericFunctionCall(n) {
			w.handleCall(n, nil, true)
			return
		}
	case "send_statement":
		w.sendChannelValue(n)
		w.handler.emitGoChannelEdges(w.ownerID, n, w.src, w.filePath, w.em)
		return
	case "unary_expression":
		if w.tryHandleRecvExpr(n) {
			return
		}
		// Non-receiving expression, traverse child nodes
	case "communication_case":
		// communication_case in the select statement needs to explicitly handle its communication operations
		// Contains send_statement (ch <- v) or receive_statement (v := <-ch / <-ch)
		comm := n.ChildByFieldName("communication")
		if comm != nil {
			w.walk(comm)
		}
		// Traverse other named child nodes (such as the statement_list function body) to continue data flow tracing
		// Note: ChildByFieldName and NamedChild return different *Node wrapped instances,
		// Equal() must be used instead of != to avoid repeated traversal
		for i := 0; i < int(n.NamedChildCount()); i++ {
			child := n.NamedChild(i)
			if comm == nil || !child.Equal(comm) {
				w.walk(child)
			}
		}
		return
	}
	for i := 0; i < int(n.NamedChildCount()); i++ {
		w.walk(n.NamedChild(i))
	}
}

func (w *goFlowWalker) handleShortVarDecl(n *sitter.Node) {
	left := n.ChildByFieldName("left")
	right := n.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	w.bindAssignment(left, right, true, int(n.StartPoint().Row)+1)
}

func (w *goFlowWalker) handleAssignment(n *sitter.Node) {
	left := n.ChildByFieldName("left")
	right := n.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	w.bindAssignment(left, right, false, int(n.StartPoint().Row)+1)
}

func (w *goFlowWalker) handleVarSpec(n *sitter.Node) {
	names := goVarSpecNames(n)
	value := n.ChildByFieldName("value")
	if len(names) == 0 {
		return
	}
	line := int(n.StartPoint().Row) + 1
	if value != nil {
		w.bindAssignmentItems(names, w.expressionList(value), true, line)
	} else {
		for _, name := range names {
			if id, ok := w.declareTarget(name, true, line); ok {
				w.initializeDeclaredZero(id, n.ChildByFieldName("type"), name)
			}
		}
	}
	w.emitLocalDeclaredTypes(n, names)
}

// emitLocalDeclaredTypes binds each local declared by a var spec to its explicit named type.
func (w *goFlowWalker) emitLocalDeclaredTypes(spec *sitter.Node, names []*sitter.Node) {
	typeNode := spec.ChildByFieldName("type")
	if !isGoDirectNamedType(typeNode) {
		return
	}
	for _, name := range names {
		if name == nil || name.Type() != "identifier" && name.Type() != basetypes.GoNilLiteral {
			continue
		}
		localName := name.Content(w.src)
		if localName == "" || localName == "_" {
			continue
		}
		line := basetypes.SourceLineFromTreeSitterRow(name.StartPoint().Row)
		localID := w.localID(localName, line, basetypes.SourceColumnFromTreeSitterColumn(name.StartPoint().Column))
		w.handler.emitGoTypedAsEdge(localID, typeNode.Content(w.src), w.filePath, line, w.imports, w.em)
	}
}

// bindAssignment is a shared LHS↔RHS handler for short_var, var_spec, and normal assignments
func (w *goFlowWalker) bindAssignment(left, right *sitter.Node, decl bool, line int) {
	w.bindAssignmentItems(w.expressionList(left), w.expressionList(right), decl, line)
}

// bindAssignmentItems binds real declaration tokens independently of AST list wrappers.
func (w *goFlowWalker) bindAssignmentItems(leftItems, rightItems []*sitter.Node, decl bool, line int) {

	if len(rightItems) == 1 && w.assignmentResultCall(rightItems[0]) != nil {
		inputScope := w.scope.clone()
		callExpr := w.assignmentResultCall(rightItems[0])
		lhsLocals := make([]string, 0, len(leftItems))
		candidateResults := make([]bool, 0, len(leftItems))
		for position, lhs := range leftItems {
			candidateResults = append(candidateResults, goContainsIndexedAccess(lhs) || goContainsIndexedAccess(rightItems[0]))
			previous, _ := w.objectBinding(lhs)
			if decl {
				previous = goObjectBinding{}
			}
			id, ok := w.declareTarget(lhs, decl, line)
			if !ok {
				lhsLocals = append(lhsLocals, "")
				continue
			}
			lhsLocals = append(lhsLocals, id)
			w.bindCallMemoryObject(id, position, callExpr, previous)
		}
		outputScope := w.scope
		w.scope = inputScope
		for position, id := range lhsLocals {
			if id != "" {
				w.bindReturnedObjectFields(id, position, callExpr)
			}
		}
		w.handleCall(callExpr, lhsLocals, false, candidateResults)
		w.scope = outputScope
		return
	}

	sources := w.assignmentSources(rightItems)
	for i, lhs := range leftItems {
		var rhsSources []string
		candidate := w.unboundIndexedAccess(lhs)
		var object goObjectBinding
		var hasObject bool
		if i < len(sources) {
			rhsSources = sources[i].values
			candidate = candidate || sources[i].candidate
			object, hasObject = sources[i].object, sources[i].hasObject
		}
		if w.writeAccess(lhs, rhsSources) {
			w.bindWrittenReference(lhs, object, hasObject, w.controlDepth > 0 || candidate)
			continue
		}
		previous, _ := w.objectBinding(lhs)
		if decl {
			previous = goObjectBinding{}
		}
		lhsID, ok := w.declareTarget(lhs, decl, line)
		if !ok {
			continue
		}
		var rhs *sitter.Node
		if i < len(rightItems) {
			rhs = rightItems[i]
		}
		if decl {
			w.bindIndexedDeclarationType(lhsID, rhs, line)
		}
		w.bindMemoryObject(lhsID, object, hasObject, rhs, previous)
		for _, src := range rhsSources {
			if src == "" || src == lhsID {
				continue
			}
			if w.mode == goFlowBase {
				w.facts.AddAssignment(basetypes.AssignmentFact{Source: src, Target: lhsID, Line: basetypes.SourceLineFromTreeSitterRow(lhs.StartPoint().Row), SourceCol: basetypes.SourceColumnFromTreeSitterColumn(lhs.StartPoint().Column), Meta: goIndexedCandidateMeta(candidate)})
				continue
			}
			w.emitValueFlow(src, lhsID, basetypes.SourceLineFromTreeSitterRow(lhs.StartPoint().Row), basetypes.SourceColumnFromTreeSitterColumn(lhs.StartPoint().Column), candidate)
		}
	}
}

// declareTarget interprets a single LHS item
func (w *goFlowWalker) declareTarget(lhs *sitter.Node, decl bool, line int) (string, bool) {
	if lhs == nil {
		return "", false
	}
	switch lhs.Type() {
	case "identifier", basetypes.GoNilLiteral:
		name := lhs.Content(w.src)
		if name == "" || name == "_" {
			return "", false
		}
		return w.bindLocal(name, basetypes.SourceLineFromTreeSitterRow(lhs.StartPoint().Row), basetypes.SourceColumnFromTreeSitterColumn(lhs.StartPoint().Column)), true
	case "selector_expression":
		if w.writeAccess(lhs, nil) {
			return w.accessValueNode(lhs, basetypes.ValueAccessWrite), true
		}
		field := lhs.ChildByFieldName("field")
		if field == nil {
			return "", false
		}
		fieldName := field.Content(w.src)
		if fieldName == "" {
			return "", false
		}
		return w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindField, Name: fieldName, TypeName: "*", IsResolved: false}), true
	case "index_expression":
		if w.writeAccess(lhs, nil) {
			return w.accessValueNode(lhs, basetypes.ValueAccessWrite), true
		}
		operand := lhs.ChildByFieldName("operand")
		if operand == nil {
			return "", false
		}
		srcs := w.exprSources(operand)
		if len(srcs) == 0 {
			return "", false
		}
		return srcs[0], true
	}
	if !decl {
		return "", false
	}
	return "", false
}

func (w *goFlowWalker) expressionList(n *sitter.Node) []*sitter.Node {
	if n == nil {
		return nil
	}
	if n.Type() != "expression_list" {
		return []*sitter.Node{n}
	}
	out := make([]*sitter.Node, 0, n.NamedChildCount())
	for i := 0; i < int(n.NamedChildCount()); i++ {
		c := n.NamedChild(i)
		if c != nil {
			out = append(out, c)
		}
	}
	return out
}

func (w *goFlowWalker) handleReturn(n *sitter.Node) {
	if n == nil {
		return
	}
	var exprs []*sitter.Node
	for i := 0; i < int(n.NamedChildCount()); i++ {
		c := n.NamedChild(i)
		if c == nil {
			continue
		}
		if c.Type() == "expression_list" {
			for j := 0; j < int(c.NamedChildCount()); j++ {
				e := c.NamedChild(j)
				if e != nil {
					exprs = append(exprs, e)
				}
			}
		} else {
			exprs = append(exprs, c)
		}
	}
	for i, e := range exprs {
		if call := goUnderlyingCallExpression(e); call != nil {
			w.handleCall(call, nil, false)
			w.recordReturnedGoCall(call, i)
			continue
		}
		sources := w.returnSources(e)
		kind := basetypes.EdgeValueFlow
		for _, src := range sources {
			if src == "" {
				continue
			}
			if w.mode == goFlowBase {
				w.facts.AddReturn(basetypes.ReturnFact{Source: src, Target: w.ownerID, Line: basetypes.SourceLineFromTreeSitterRow(e.StartPoint().Row), SourceCol: basetypes.SourceColumnFromTreeSitterColumn(e.StartPoint().Column), Position: i, Kind: kind, Meta: goIndexedCandidateMeta(goContainsIndexedAccess(e) || w.hasAlternativeValues(e))})
				continue
			}
			meta := goIndexedCandidateMeta(goContainsIndexedAccess(e) || w.hasAlternativeValues(e))
			if meta == nil {
				meta = make(map[string]any)
			}
			meta[basetypes.MetaReturnPosition] = i
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: src, To: w.em.Result.EndpointIdentity(w.ownerID), Kind: kind,
				SourceFile: w.filePath, SourceNode: e,
				Origin: basetypes.OriginASTResolved,
				Meta:   meta,
			}))
		}
	}
}

func (w *goFlowWalker) handleRangeClause(n *sitter.Node) {
	left := n.ChildByFieldName("left")
	right := n.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	rhsSources := w.flowSources(right)
	leftItems := w.expressionList(left)
	for position, lhs := range leftItems {
		if lhs == nil || lhs.Type() != "identifier" && lhs.Type() != basetypes.GoNilLiteral {
			continue
		}
		name := lhs.Content(w.src)
		if name == "" || name == "_" {
			continue
		}
		id := w.bindLocal(name, basetypes.SourceLineFromTreeSitterRow(lhs.StartPoint().Row), basetypes.SourceColumnFromTreeSitterColumn(lhs.StartPoint().Column))
		for _, src := range rhsSources {
			if src == "" || src == id {
				continue
			}
			if w.mode == goFlowBase {
				w.facts.AddAssignment(basetypes.AssignmentFact{Source: src, Target: id, Line: basetypes.SourceLineFromTreeSitterRow(lhs.StartPoint().Row), SourceCol: basetypes.SourceColumnFromTreeSitterColumn(lhs.StartPoint().Column), Meta: goIndexedCandidateMeta(true)})
				continue
			}
			w.emitValueFlow(src, id, basetypes.SourceLineFromTreeSitterRow(lhs.StartPoint().Row), basetypes.SourceColumnFromTreeSitterColumn(lhs.StartPoint().Column), true)
		}
		if position == len(leftItems)-1 {
			w.bindRangeElementReference(id, right, len(leftItems))
		}
	}
}

// bindRangeElementReference attaches the value slot of a known container to the
// possible referenced allocations without treating the whole container as an element.
func (w *goFlowWalker) bindRangeElementReference(target string, containerNode *sitter.Node, slots int) {
	container, ok := w.objectBinding(containerNode)
	if !ok {
		return
	}
	containerType := w.tenv[strings.TrimSpace(containerNode.Content(w.src))]
	isChannel := strings.HasPrefix(containerType, "chan ") || strings.HasPrefix(containerType, "<-chan ")
	// A single array/slice range slot is the index; only channels yield a value in slot zero.
	if slots < 2 && !isChannel {
		return
	}
	var references []valueflow.ObjectReference
	if isChannel {
		if location, ok := w.channelLocation(containerNode); ok {
			references = w.memory.References(location)
		}
	} else {
		references = w.memory.ElementReferences(container.location(w.ownerID))
	}
	if len(references) == 0 {
		w.memory.CopyElementFields(container.location(w.ownerID), valueflow.Location{ObjectID: target, OwnerID: w.ownerID})
		w.reportMemoryBudget(containerNode)
		return
	}
	// Candidate selection belongs to item. Joining the allocations here contaminates
	// saved pointers even for a read-only loop (TestReviewRangeDoesNotAliasIndependentElements).
	w.objects[target] = goReferenceBinding(references)
	w.memory.CopyElementFields(container.location(w.ownerID), valueflow.Location{ObjectID: target, OwnerID: w.ownerID})
	w.reportMemoryBudget(containerNode)
}

// tryHandleRecvExpr checks whether unary_expression is channel reception (<-ch)
// If so, emit EdgeRecvs edges and return true, otherwise return false
func (w *goFlowWalker) tryHandleRecvExpr(n *sitter.Node) bool {
	op := n.ChildByFieldName("operator")
	if op == nil || op.Content(w.src) != "<-" {
		return false
	}
	w.handler.emitGoChannelEdges(w.ownerID, n, w.src, w.filePath, w.em)
	return true
}
