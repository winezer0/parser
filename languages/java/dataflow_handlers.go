package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	javaframework "github.com/winezer0/parser/languages/java/framework"
	javasyntax "github.com/winezer0/parser/languages/java/syntax"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *javaFlowWalker) handleLocalVarDecl(node *sitter.Node) {
	typeName := ""
	if ty := node.ChildByFieldName("type"); ty != nil {
		typeName = javasyntax.NormalizeTypeName(ty.Content(w.src))
	}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		d := node.NamedChild(i)
		if d == nil || d.Type() != "variable_declarator" {
			continue
		}
		nameNode := d.ChildByFieldName("name")
		if nameNode == nil {
			continue
		}
		name := nameNode.Content(w.src)
		if name == "" || name == "_" {
			continue
		}
		line := int(d.StartPoint().Row) + 1
		localID := w.javaEnsureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(d.StartPoint().Column), typeName)
		w.scope.declare(name, localID, typeName)
		val := d.ChildByFieldName("value")
		if val != nil {
			w.bindJavaReference(localID, typeName, val)
			w.initializeArrayLocations(localID, val)
			w.initializeFieldLocations(localID, val)
			if w.skipJavaBaseCallResult(val, line) {
				w.scope.bindings[name] = []string{localID}
				continue
			}
			sources := w.javaAssignmentSources(val)
			for _, source := range sources {
				w.emitJavaAssignment(source, localID, d)
			}
			w.recordJavaCallResult(val, localID, line)
		}
	}
}

// handleJavaScopedLocalDecl consumes the producer's declaration type for catch and resources.
func (w *javaFlowWalker) handleJavaScopedLocalDecl(node *sitter.Node) {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return
	}
	name := nameNode.Content(w.src)
	var fact *basetypes.LexicalBindingFact
	for i := range w.em.Result.LexicalSnapshot.Bindings {
		candidate := &w.em.Result.LexicalSnapshot.Bindings[i]
		if candidate.Name == name && candidate.Declaration == javaSourcePosition(nameNode) {
			fact = candidate
			break
		}
	}
	if fact == nil {
		return
	}
	typeName := javasyntax.NormalizeTypeName(fact.TypeName)
	line := basetypes.SourceLineFromTreeSitterRow(nameNode.StartPoint().Row)
	id := w.javaEnsureLocalNode(name, line, basetypes.SourceColumnFromTreeSitterColumn(nameNode.StartPoint().Column), typeName)
	w.scope.declare(name, id, typeName)
	value := node.ChildByFieldName("value")
	if value == nil {
		return
	}
	for _, source := range w.javaAssignmentSources(value) {
		w.emitJavaAssignment(source, id, nameNode)
	}
	w.recordJavaCallResult(value, id, line)
}

func (w *javaFlowWalker) handleAssignment(node *sitter.Node) {
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	if access, ok := w.memberLocation(left); ok {
		w.writeLocationValue(access, right)
		return
	}
	line := int(node.StartPoint().Row) + 1
	sources := w.javaAssignmentSources(right)
	if left.Type() == "identifier" {
		name := left.Content(w.src)
		selected := javaLexicalLookup(w.em.Result, left, name, basetypes.LexicalNamespaceValue)
		binding := javaSelectedBinding(w.em, left, selected.Binding)
		if binding.id != "" && (selected.State == basetypes.LexicalBound || selected.State == basetypes.LexicalUninitialized) {
			targetID := binding.id
			if w.controlDepth == 0 && selected.State == basetypes.LexicalBound {
				targetID = w.javaEnsureLocalNode(name, basetypes.SourceLineFromTreeSitterRow(left.StartPoint().Row), basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column), w.scope.types[name])
			}
			w.bindJavaReference(targetID, w.scope.types[name], right)
			w.initializeArrayLocations(targetID, right)
			w.initializeFieldLocations(targetID, right)
			for _, source := range sources {
				w.emitJavaAssignment(source, targetID, node)
			}
			if w.skipJavaBaseCallResult(right, line) {
				w.scope.bindings[name] = []string{targetID}
				return
			}
			w.recordJavaCallResult(right, targetID, line)
			if w.controlDepth == 0 {
				w.scope.bindings[name] = []string{targetID}
			} else {
				w.appendJavaValueSources(name, sources)
			}
		}
	} else if left.Type() == "field_access" {
		fieldID := w.javaResolveFieldAccess(left)
		if fieldID != "" {
			w.emitJavaValueFlow(sources, fieldID, line, basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column))
		}
	}
}

// appendJavaValueSources retains nonempty propagation sources for the selected slot.
func (w *javaFlowWalker) appendJavaValueSources(name string, sources []string) {
	for _, source := range sources {
		if source != "" {
			w.scope.bindings[name] = append(w.scope.bindings[name], source)
		}
	}
}

func (w *javaFlowWalker) handleCall(node *sitter.Node) {
	w.refineJavaCallReceiver(node)
	args := node.ChildByFieldName("arguments")
	if args == nil {
		return
	}
	name := javaCallMethodName(node, w.src)
	if name == "" {
		return
	}
	// semantic classification
	fn := node.ChildByFieldName("function")
	if fn == nil {
		fn = node
	}
	cs := javaframework.ClassifyCall(fn, w.src, w.em.Result.ImportBindingFacts, w.javaHTTPReceiverType(fn))
	if w.javaImportedResponseTypeIsShadowed(fn) {
		cs = basetypes.FlowSemanticFact{}
	}
	lineNum := int(node.StartPoint().Row) + 1
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageJava, IsResolved: false}
	calleeNode.ArgCount = javaCallArgCount(node)
	calleeID := w.em.ToNodeID(calleeNode)
	defer w.recordJavaCallEffects(node, calleeNode)
	if w.mode == javaFlowFull && w.facts != nil && w.facts.HasBaseCompleteCallAt(w.ownerID, calleeID, lineNum, basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)) {
		return
	}
	fact := basetypes.CallFact{Caller: w.ownerID, Callee: calleeID, CalleeNode: calleeNode, CallLine: lineNum, CallCol: basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column), BaseComplete: true}
	fact.CallSiteID, fact.OccurrenceID = w.em.InvocationIdentity(fact.Caller, fact.CalleeNode, node)
	fact.Semantic = basetypes.FlowSemanticFact{Category: cs.Category, Helper: cs.Helper}
	argIndex := 0
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		var sourceMeta map[string]any
		if arg.Type() == operationSyntaxMethodInvocation {
			sourceMeta = map[string]any{basetypes.MetaInlineCallResult: true}
		}
		if arg.Type() == "field_access" {
			sourceMeta = javaReturnChainMeta(arg.ChildByFieldName("object"), w.src, w.em.Result, w.ownerID)
		}
		sources := w.flowSources(arg)
		uncertainStorage := w.javaUncertainStorageArgument(arg)
		if len(sources) == 0 && w.mode == javaFlowFull && uncertainStorage != "" {
			sources = []string{uncertainStorage}
			sourceMeta = map[string]any{basetypes.MetaCandidate: true, basetypes.MetaValueProof: basetypes.ValueProofCandidate, basetypes.MetaValueAssumption: basetypes.ValueAssumptionMayAlias}
		}
		for _, source := range sources {
			meta := map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(argIndex)}
			for key, value := range sourceMeta {
				meta[key] = value
			}
			if cs.Category != "" {
				meta[basetypes.MetaSemanticCategory] = cs.Category
				meta[basetypes.MetaHelper] = cs.Helper
			}
			if w.mode == javaFlowBase {
				fact.ArgumentFacts = append(fact.ArgumentFacts, basetypes.CallArgumentFact{Source: source, Position: basetypes.ParameterIndexFromZeroBased(argIndex), Meta: meta})
				continue
			}
			w.emitJavaArgOf([]string{source}, fact, argIndex, sourceMeta)
		}
		if w.mode == javaFlowBase && len(sources) == 0 && (!isJavaBaseSource(arg) || uncertainStorage != "") {
			fact.BaseComplete = false
		}
		argIndex++
	}
	if w.mode == javaFlowBase && w.facts != nil {
		w.facts.AddCall(fact)
	}
}

// javaHTTPReceiverType uses the authoritative receiver declaration before framework classification.
func (w *javaFlowWalker) javaHTTPReceiverType(fn *sitter.Node) string {
	if fn == nil {
		return ""
	}
	object := fn.ChildByFieldName("object")
	if object == nil {
		return ""
	}
	if constructed := javasyntax.ConstructedReceiverType(object, w.src); constructed != "" {
		return constructed
	}
	if object.Type() != "identifier" {
		return ""
	}
	typed, _ := javaLexicalReceiverType(w.em.Result, fn, object.Content(w.src))
	return typed
}

// javaImportedResponseTypeIsShadowed keeps unknown occupancy from becoming a framework type.
func (w *javaFlowWalker) javaImportedResponseTypeIsShadowed(fn *sitter.Node) bool {
	if fn == nil {
		return false
	}
	object := fn.ChildByFieldName("object")
	if object == nil {
		return false
	}
	receiver := strings.TrimSpace(object.Content(w.src))
	if receiver != "ResponseEntity" && !strings.HasPrefix(receiver, "ResponseEntity.") {
		return false
	}
	selected := javaLexicalLookup(w.em.Result, fn, "ResponseEntity", basetypes.LexicalNamespaceValue)
	return selected.State != basetypes.LexicalAbsent
}

// skipJavaBaseCallResult reports whether BaseValueFlow already owns a direct call result.
func (w *javaFlowWalker) skipJavaBaseCallResult(expr *sitter.Node, line int) bool {
	if w.mode != javaFlowFull || w.facts == nil || expr == nil || expr.Type() != "method_invocation" {
		return false
	}
	name := javaCallMethodName(expr, w.src)
	if name == "" {
		return false
	}
	callee := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, Language: basetypes.LanguageJava, IsResolved: false}
	callee.ArgCount = javaCallArgCount(expr)
	calleeID := w.em.ToNodeID(callee)
	return w.facts.HasBaseCompleteCallAt(w.ownerID, calleeID, line, basetypes.SourceColumnFromTreeSitterColumn(expr.StartPoint().Column))
}

// handleReturnStatement records the actual returned expression in Java's single return slot.
func (w *javaFlowWalker) handleReturnStatement(node *sitter.Node) {
	expr := node.ChildByFieldName("expression")
	if expr == nil {
		for i := 0; i < int(node.NamedChildCount()); i++ {
			c := node.NamedChild(i)
			if c != nil && c.Type() != ";" {
				expr = c
				break
			}
		}
	}
	if expr == nil {
		return
	}
	w.handleJavaReturnExpr(expr)
}

// handleJavaReturnExpr records block and expression-body lambda returns alike.
func (w *javaFlowWalker) handleJavaReturnExpr(expr *sitter.Node) {
	if expr == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(expr.StartPoint().Row)
	col := basetypes.SourceColumnFromTreeSitterColumn(expr.StartPoint().Column)
	if expr.Type() == "method_invocation" {
		w.recordJavaCallResult(expr, w.ownerID, basetypes.SourceLineFromTreeSitterRow(expr.StartPoint().Row))
		return
	}
	sources := w.flowSources(expr)
	for _, source := range sources {
		if w.mode == javaFlowBase && w.facts != nil {
			kind := basetypes.EdgeValueFlow
			w.facts.AddReturn(basetypes.ReturnFact{Source: source, Target: w.ownerID, Line: line, SourceCol: col, Kind: kind})
			continue
		}
		edge := w.em.Edge(tsemitter.EdgeSpec{From: source, To: w.em.Result.EndpointIdentity(w.ownerID), Kind: basetypes.EdgeValueFlow,
			Line: line, SourceCol: col, Meta: map[string]any{basetypes.MetaReturnPosition: 0}})
		w.em.Result.AddEdge(edge)
	}
}
