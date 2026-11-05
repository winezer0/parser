package php

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *phpFlowWalker) handlePhpAssignment(node *sitter.Node) {
	if node.Type() != "assignment_expression" {
		return
	}
	left := node.ChildByFieldName("left")
	right := node.ChildByFieldName("right")
	if left == nil || right == nil {
		return
	}
	if access, ok := w.memberLocation(left); ok {
		w.rememberPhpCallableSnapshots(right)
		w.writeLocationValue(access, right)
		w.rememberPhpArrayCallableWrite(left, right, access.Location.ObjectID)
		return
	}
	if left.Type() == "variable_name" || left.Type() == "variable" {
		text := strings.TrimSpace(left.Content(w.src))
		name := strings.TrimPrefix(text, "$")
		if name == "" {
			return
		}
		key := w.bindingKey(left, true)
		if key == "" {
			w.phpDynamicAssignment(left, right)
			return
		}
		line := int(left.StartPoint().Row) + 1
		var localID string
		if ids, ok := w.scope.bindings[key]; ok && len(ids) > 0 {
			localID = ids[0]
			if w.controlDepth == 0 {
				localID = w.phpWriteVersion(left, name)
			}
		} else {
			lookup := w.bindingAt(left, true)
			localID = w.expressions.graphDeclaration(lookup.Binding)
			if localID == "" {
				return
			}
		}
		var sources []string
		w.rememberPhpCallableSnapshots(right)
		if phpUnderlyingCall(right) == nil {
			sources = w.flowSources(right)
			if w.mode == phpFlowFull {
				sources = dedupePhpStrings(append(sources, w.phpNestedCallableSources(right)...))
			}
		}
		curlMode := w.phpCurlContentMode(right)
		for _, srcID := range sources {
			w.emitPhpAssignment(srcID, localID, line)
		}
		if w.mode == phpFlowBase {
			if curlMode != basetypes.CallContentModeOutput {
				w.recordPhpCallResult(right, localID)
			}
		} else if callee, ok := w.phpCallTargetNode(right); ok {
			calleeID := w.em.ToNodeID(callee)
			if curlMode != basetypes.CallContentModeOutput && (w.facts == nil || !w.facts.HasBaseCompleteCall(w.ownerID, calleeID, line)) {
				w.handlePhpReturnsToExpr(right, localID)
			}
		}
		if curlMode == "" {
			w.bindPhpCapturedOutput(right, localID)
		}
		w.bindLocationObject(localID, right)
		w.recordPhpOpaqueConstructor(right, localID)
		w.trackPhpCurlAssignment(left, right, localID)
		w.scope.bindings[key] = []string{localID}
		w.bindPhpDeferredConstructorCapture(key, localID)
		return
	}
	if left.Type() == "member_access_expression" || left.Type() == "nullsafe_member_access_expression" {
		if w.mode != phpFlowFull {
			return
		}
		fieldPath := w.phpFieldPath(left)
		if fieldPath != "" {
			line := int(left.StartPoint().Row) + 1
			col := basetypes.SourceColumnFromTreeSitterColumn(left.StartPoint().Column)
			site := phpFieldWriteSite{ownerID: w.ownerID, line: line, col: col}
			if _, exists := w.fieldWriteSites[site]; exists {
				return
			}
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: w.ownerID,
				To:   basetypes.ToNode{NodeKind: basetypes.KindField, Name: fieldPath, Language: basetypes.LanguagePHP, IsResolved: false},
				Kind: basetypes.EdgeWrites, SourceFile: w.filePath, Line: line, SourceCol: col,
			}))
			if w.fieldWriteSites == nil {
				w.fieldWriteSites = make(map[phpFieldWriteSite]struct{})
			}
			w.fieldWriteSites[site] = struct{}{}
		}
	}
}

func (w *phpFlowWalker) handlePhpCall(node *sitter.Node) {
	w.stampPhpCallReceiver(node)
	curlFunction := w.phpGlobalFunctionName(node)
	curlMode := w.phpCurlContentMode(node)
	if curlMode != "" {
		w.emitPhpCurlContentMode(node, curlMode)
	}
	if curlFunction == "" {
		w.invalidatePhpCurlCallValues(node)
	} else {
		w.trackPhpCurlCall(node, curlFunction, curlMode)
	}
	calleeNode, ok := w.phpCallTargetNode(node)
	if !ok {
		return
	}
	calleeTo := w.em.ToNodeID(calleeNode)
	line := int(node.StartPoint().Row) + 1
	col := basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column)
	w.recordPhpOpaqueCallEffects(node, calleeNode, line, col)
	if !phpCurlCallHasNoDirectOutput(curlFunction, curlMode) {
		w.recordPhpCallOutput(node)
	}
	if w.mode == phpFlowFull && w.facts != nil && w.facts.HasBaseCompleteCall(w.ownerID, calleeTo, line) {
		return
	}
	args := node.ChildByFieldName("arguments")
	if args == nil && node.Type() == phpObjectCreationExpression {
		args = phpCreationArguments(node)
	}
	if args == nil {
		return
	}
	for i := 0; i < int(args.NamedChildCount()); i++ {
		arg := args.NamedChild(i)
		if arg == nil {
			continue
		}
		sources := w.flowSources(arg)
		for _, srcID := range sources {
			if w.mode == phpFlowBase {
				if w.facts != nil {
					w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeTo, CalleeNode: calleeNode, CallLine: line, CallCol: col, BaseComplete: true, ArgumentFacts: []basetypes.CallArgumentFact{{Source: srcID, Position: basetypes.ParameterIndexFromZeroBased(i), Meta: map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i)}}}})
				}
				continue
			}
			w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
				From: srcID, To: calleeNode, Kind: basetypes.EdgeArgOf,
				SourceFile: w.filePath, Line: line, SourceCol: col, Meta: map[string]any{basetypes.MetaArgIndex: basetypes.ParameterIndexFromZeroBased(i), basetypes.MetaCallerCallable: w.ownerID},
			}))
		}
		if w.mode == phpFlowBase && len(sources) == 0 && !w.isPhpBaseSource(arg) && w.facts != nil {
			w.facts.AddCall(basetypes.CallFact{Caller: w.ownerID, Callee: calleeTo, CalleeNode: calleeNode, CallLine: line, CallCol: col, BaseComplete: false})
		}
	}
}

const (
	phpCurlInitFunction         = "curl_init"
	phpCurlExecFunction         = "curl_exec"
	phpCurlGetInfoFunction      = "curl_getinfo"
	phpCurlCloseFunction        = "curl_close"
	phpCurlSetOptFunction       = "curl_setopt"
	phpCurlSetOptArrayFunction  = "curl_setopt_array"
	phpCurlReturnTransferOption = "CURLOPT_RETURNTRANSFER"
)

// phpCurlCallHasNoDirectOutput excludes cURL handle/configuration helpers from output-buffer candidates.
func phpCurlCallHasNoDirectOutput(name, mode string) bool {
	if name == phpCurlExecFunction {
		return mode == basetypes.CallContentModeReturn
	}
	switch name {
	case phpCurlInitFunction, phpCurlGetInfoFunction, phpCurlCloseFunction, phpCurlSetOptFunction, phpCurlSetOptArrayFunction:
		return true
	default:
		return false
	}
}

// phpGlobalFunctionName returns only an unshadowed global function spelling.
func (w *phpFlowWalker) phpGlobalFunctionName(call *sitter.Node) string {
	call = phpUnderlyingCall(call)
	if call == nil || call.Type() != "function_call_expression" || w.expressions == nil || w.expressions.namespaceAt(call) != "" {
		return ""
	}
	function := call.ChildByFieldName("function")
	if function == nil || function.Type() != "name" {
		return ""
	}
	name := strings.ToLower(strings.TrimSpace(function.Content(w.src)))
	if name == "" || w.expressions.lookup(name, basetypes.LexicalNamespaceFunction, function).State != basetypes.LexicalAbsent {
		return ""
	}
	return name
}

// phpCurlContentMode resolves only direct option writes to one unambiguous local handle.
func (w *phpFlowWalker) phpCurlContentMode(call *sitter.Node) string {
	call = phpUnderlyingCall(call)
	if w.phpGlobalFunctionName(call) != phpCurlExecFunction {
		return ""
	}
	args, ok := phpPositionalArgumentValues(call)
	if !ok || len(args) == 0 {
		return ""
	}
	handle, ok := w.phpCurlHandleIdentity(args[0])
	if !ok {
		return ""
	}
	transfer, known := w.curlReturnTransfer[handle]
	if !known {
		return ""
	}
	if transfer {
		return basetypes.CallContentModeReturn
	}
	return basetypes.CallContentModeOutput
}

// phpCurlHandleIdentity selects only one directly named handle value.
func (w *phpFlowWalker) phpCurlHandleIdentity(expression *sitter.Node) (string, bool) {
	if phpDirectVariableExpression(expression) == nil {
		return "", false
	}
	values := w.flowSources(expression)
	if len(values) != 1 || values[0] == "" {
		return "", false
	}
	value := values[0]
	identity := w.curlHandleAliases[value]
	return identity, identity != ""
}

// phpDirectVariableExpression unwraps only a single variable value.
func phpDirectVariableExpression(node *sitter.Node) *sitter.Node {
	for node != nil {
		switch node.Type() {
		case "argument", "named_argument", "parenthesized_expression", "reference_modifier":
			if node.NamedChildCount() != 1 {
				return nil
			}
			node = node.NamedChild(0)
		case "variable_name":
			return node
		default:
			return nil
		}
	}
	return nil
}

// trackPhpCurlAssignment carries option state only over unconditional direct handle copies.
func (w *phpFlowWalker) trackPhpCurlAssignment(left, right *sitter.Node, target string) {
	if w.curlHandleAliases == nil {
		w.curlHandleAliases = map[string]string{}
	}
	if w.curlReturnTransfer == nil {
		w.curlReturnTransfer = map[string]bool{}
	}
	key := w.bindingKey(left, false)
	if ids := w.scope.bindings[key]; len(ids) > 0 && w.controlDepth > 0 {
		if identity := w.curlHandleAliases[ids[0]]; identity != "" {
			w.invalidatePhpCurlIdentity(identity)
		}
		return
	}
	if w.controlDepth > 0 {
		return
	}
	if w.phpGlobalFunctionName(right) == phpCurlInitFunction {
		w.curlHandleAliases[target] = target
		w.curlReturnTransfer[target] = false
		return
	}
	if phpDirectVariableExpression(right) != nil {
		if values := w.flowSources(right); len(values) == 1 {
			if identity := w.curlHandleAliases[values[0]]; identity != "" {
				w.curlHandleAliases[target] = identity
				return
			}
		}
	}
	delete(w.curlHandleAliases, target)
}

// trackPhpCurlCall updates known option state and invalidates handles passed to other operations.
func (w *phpFlowWalker) trackPhpCurlCall(call *sitter.Node, name, mode string) {
	args, ok := phpPositionalArgumentValues(call)
	if !ok {
		w.invalidatePhpCurlCallValues(call)
		return
	}
	switch name {
	case phpCurlExecFunction, phpCurlGetInfoFunction:
		return
	case phpCurlSetOptFunction:
		w.trackPhpCurlSetOpt(call, args)
		return
	case phpCurlSetOptArrayFunction:
		w.trackPhpCurlSetOptArray(args)
		return
	case phpCurlCloseFunction:
		if len(args) > 0 {
			w.invalidatePhpCurlExpression(args[0])
		}
		return
	case phpCurlInitFunction:
		return
	default:
		w.invalidatePhpCurlCallValues(call)
	}
}

// trackPhpCurlSetOpt narrows state only for an explicit global option name and boolean literal.
func (w *phpFlowWalker) trackPhpCurlSetOpt(call *sitter.Node, args []*sitter.Node) {
	if len(args) != 3 {
		w.invalidatePhpCurlArguments(args)
		return
	}
	handle, ok := w.phpCurlHandleIdentity(args[0])
	if !ok {
		w.invalidatePhpCurlArguments(args)
		return
	}
	w.setPhpCurlReturnTransfer(handle, args[1], args[2])
}

// trackPhpCurlSetOptArray models a bounded set of literal content-mode options.
func (w *phpFlowWalker) trackPhpCurlSetOptArray(args []*sitter.Node) {
	if len(args) != 2 {
		w.invalidatePhpCurlArguments(args)
		return
	}
	handle, ok := w.phpCurlHandleIdentity(args[0])
	if !ok {
		w.invalidatePhpCurlArguments(args)
		return
	}
	if w.controlDepth > 0 {
		w.invalidatePhpCurlIdentity(handle)
		return
	}
	option, value, ok := w.phpCurlArrayReturnTransferValue(args[1])
	if !ok {
		delete(w.curlReturnTransfer, handle)
		return
	}
	if option != nil {
		w.setPhpCurlReturnTransfer(handle, option, value)
	}
}

func (w *phpFlowWalker) setPhpCurlReturnTransfer(handle string, option, value *sitter.Node) {
	if w.controlDepth > 0 {
		w.invalidatePhpCurlIdentity(handle)
		return
	}
	if option == nil || option.Type() != "name" || strings.TrimSpace(option.Content(w.src)) != phpCurlReturnTransferOption || w.expressions == nil || w.expressions.namespaceAt(option) != "" || w.expressions.lookup(phpCurlReturnTransferOption, basetypes.LexicalNamespaceConstant, option).State != basetypes.LexicalAbsent {
		delete(w.curlReturnTransfer, handle)
		return
	}
	if value == nil || value.Type() != "boolean" {
		delete(w.curlReturnTransfer, handle)
		return
	}
	switch strings.ToLower(strings.TrimSpace(value.Content(w.src))) {
	case "true":
		w.curlReturnTransfer[handle] = true
	case "false":
		w.curlReturnTransfer[handle] = false
	default:
		delete(w.curlReturnTransfer, handle)
	}
}

// invalidatePhpCurlCallValues clears option state for tracked handles passed through unknown calls.
func (w *phpFlowWalker) invalidatePhpCurlCallValues(call *sitter.Node) {
	w.invalidatePhpCurlArguments(mustPhpCallArguments(call))
	if receiver := call.ChildByFieldName("object"); receiver != nil {
		w.invalidatePhpCurlExpression(receiver)
	}
}

// mustPhpCallArguments returns positional values when available and no values for unsupported call syntax.
func mustPhpCallArguments(call *sitter.Node) []*sitter.Node {
	args, ok := phpPositionalArgumentValues(call)
	if !ok {
		return nil
	}
	return args
}

// invalidatePhpCurlArguments invalidates every directly named tracked handle argument.
func (w *phpFlowWalker) invalidatePhpCurlArguments(args []*sitter.Node) {
	for _, argument := range args {
		w.invalidatePhpCurlExpression(argument)
	}
}

// invalidatePhpCurlExpression drops state only when the expression has one direct local value.
func (w *phpFlowWalker) invalidatePhpCurlExpression(expression *sitter.Node) {
	seen := map[string]struct{}{}
	var visit func(*sitter.Node)
	visit = func(node *sitter.Node) {
		if node == nil {
			return
		}
		if node.Type() == "variable_name" {
			if identity, ok := w.phpCurlHandleIdentity(node); ok {
				if _, exists := seen[identity]; !exists {
					seen[identity] = struct{}{}
					w.invalidatePhpCurlIdentity(identity)
				}
			}
		}
		for i := 0; i < int(node.NamedChildCount()); i++ {
			visit(node.NamedChild(i))
		}
	}
	visit(expression)
}

// invalidatePhpCurlIdentity removes every alias of a handle whose option state is no longer known.
func (w *phpFlowWalker) invalidatePhpCurlIdentity(identity string) {
	delete(w.curlReturnTransfer, identity)
	for value, candidate := range w.curlHandleAliases {
		if candidate == identity {
			delete(w.curlHandleAliases, value)
		}
	}
}

// emitPhpCurlContentMode adds a bounded option fact through normal edge construction and deduplication.
func (w *phpFlowWalker) emitPhpCurlContentMode(call *sitter.Node, mode string) {
	call = phpUnderlyingCall(call)
	if call == nil || w.em == nil || w.em.Result == nil {
		return
	}
	line := basetypes.SourceLineFromTreeSitterRow(call.StartPoint().Row)
	column := basetypes.SourceColumnFromTreeSitterColumn(call.StartPoint().Column)
	for _, edge := range w.em.Result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeCalls || edge.From != w.ownerID || edge.SourceFile != w.filePath || edge.Line != line || edge.SourceCol != column {
			continue
		}
		w.em.Result.AddEdge(basetypes.CloneEdgeWithMeta(edge, map[string]any{basetypes.MetaCallContentMode: mode}))
		return
	}
}

func (w *phpFlowWalker) handlePhpReturn(node *sitter.Node) {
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
	w.handlePhpReturnExpression(expr, basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row))
}

// handlePhpReturnExpression shares explicit and arrow expression return semantics.
func (w *phpFlowWalker) handlePhpReturnExpression(expr *sitter.Node, line int) {
	if call := phpUnderlyingCall(expr); call != nil {
		curlMode := w.phpCurlContentMode(call)
		if curlMode == "" {
			w.bindPhpCapturedOutput(call, w.ownerID)
		}
		if curlMode == basetypes.CallContentModeOutput {
			return
		}
		if w.mode == phpFlowBase {
			w.recordPhpCallResult(call, w.ownerID)
		} else {
			w.handlePhpReturnsToExpr(call, w.ownerID)
		}
		return
	}
	sources := w.flowSources(expr)
	if w.mode == phpFlowBase && len(sources) == 0 {
		switch expr.Type() {
		case "function_call_expression", "member_call_expression", "scoped_call_expression":
			if callee, ok := w.phpCallTargetNode(expr); ok {
				sources = []string{w.em.ToNodeID(callee)}
			}
		}
	}
	for _, srcID := range sources {
		if srcID == "" {
			continue
		}
		kind := basetypes.EdgeValueFlow
		switch expr.Type() {
		case "function_call_expression", "member_call_expression", "scoped_call_expression":
			kind = basetypes.EdgeReturnsTo
		}
		if w.mode == phpFlowBase && w.facts != nil {
			w.facts.AddReturn(basetypes.ReturnFact{Source: srcID, Target: w.ownerID, Line: line, Kind: kind})
			continue
		}
		w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
			From: srcID, To: basetypes.ToNodeFromID(w.ownerID), Kind: kind,
			SourceFile: w.filePath, Line: line,
		}))
	}
}

func (w *phpFlowWalker) phpFieldPath(node *sitter.Node) string {
	if node == nil {
		return ""
	}
	obj := node.ChildByFieldName("object")
	nameNode := node.ChildByFieldName("name")
	if obj == nil || nameNode == nil {
		return ""
	}
	objText := strings.TrimSpace(obj.Content(w.src))
	nameText := strings.TrimSpace(nameNode.Content(w.src))
	if objText == "" || nameText == "" {
		return ""
	}
	return objText + "." + nameText
}
