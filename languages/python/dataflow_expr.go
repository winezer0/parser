package python

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

func (w *pyFlowWalker) exprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier":
		name := strings.TrimSpace(node.Content(w.src))
		return append([]string(nil), w.scope.bindings[name]...)
	case basetypes.MetaAttribute:
		return nil
	case "call":
		callee := w.pyCallExprTarget(node)
		if callee != "" {
			return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, IsResolved: false}, w.em.ContextSnapshot())}
		}
	case "integer", "float":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguagePython, IsResolved: false}, w.em.ContextSnapshot())}
	case "string", "concatenated_string":
		return w.pyStringLiteralSources(node)
	case "true":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "true", Language: basetypes.LanguagePython, IsResolved: false}, w.em.ContextSnapshot())}
	case "false":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "false", Language: basetypes.LanguagePython, IsResolved: false}, w.em.ContextSnapshot())}
	case "none":
		return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "none", Language: basetypes.LanguagePython, IsResolved: false}, w.em.ContextSnapshot())}
	case "parenthesized_expression":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "binary_operator":
		var sources []string
		left := node.ChildByFieldName("left")
		right := node.ChildByFieldName("right")
		sources = append(sources, w.exprSources(left)...)
		sources = append(sources, w.exprSources(right)...)
		return dedupePyStrings(sources)
	case "unary_operator":
		arg := node.ChildByFieldName("argument")
		if arg != nil {
			return w.exprSources(arg)
		}
	case "conditional_expression":
		var sources []string
		if con := node.ChildByFieldName("consequence"); con != nil {
			sources = append(sources, w.exprSources(con)...)
		}
		if alt := node.ChildByFieldName("alternative"); alt != nil {
			sources = append(sources, w.exprSources(alt)...)
		}
		return dedupePyStrings(sources)
	case "list", "set", "tuple", "dictionary":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupePyStrings(sources)
	case "list_comprehension", "set_comprehension", "dictionary_comprehension", "generator_expression":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupePyStrings(sources)
	case "named_expression":
		val := node.ChildByFieldName("value")
		if val != nil {
			return w.exprSources(val)
		}
	case "await", "yield", "yield_from":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "subscript":
		val := node.ChildByFieldName("value")
		if val != nil {
			return w.exprSources(val)
		}
	case "splat_argument", "dictionary_splat_argument":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case "pair":
		val := node.ChildByFieldName("value")
		if val != nil {
			return w.exprSources(val)
		}
	case "keyword_argument":
		val := node.ChildByFieldName("value")
		if val != nil {
			return w.exprSources(val)
		}
	}
	var sources []string
	for i := 0; i < int(node.NamedChildCount()); i++ {
		sources = append(sources, w.exprSources(node.NamedChild(i))...)
	}
	return dedupePyStrings(sources)
}

// flowSources selects the expression sources permitted by the active flow mode.
func (w *pyFlowWalker) flowSources(node *sitter.Node) []string {
	if w.mode == pyFlowBase {
		return w.simpleExprSources(node)
	}
	if w.mode == pyFlowFull && w.isSimpleFlowRoot(node) {
		return nil
	}
	return w.exprSources(node)
}

// simpleExprSources returns bounded Python sources for BaseValueFlow.
func (w *pyFlowWalker) simpleExprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "identifier", basetypes.MetaAttribute:
		return w.exprSources(node)
	case "integer", "float", "string", "concatenated_string", "true", "false", "none":
		return w.exprSources(node)
	case "parenthesized_expression":
		if node.NamedChildCount() > 0 {
			return w.simpleExprSources(node.NamedChild(0))
		}
	}
	return nil
}

// isSimpleFlowRoot reports roots whose direct propagation is owned by BaseValueFlow.
func (w *pyFlowWalker) isSimpleFlowRoot(node *sitter.Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "identifier", "integer", "float", "string", "concatenated_string", "true", "false", "none":
		return true
	case "parenthesized_expression":
		if node.NamedChildCount() == 0 {
			return false
		}
		return w.isSimpleFlowRoot(node.NamedChild(0))
	default:
		return false
	}
}

func (w *pyFlowWalker) pyStringLiteralSources(node *sitter.Node) []string {
	text := node.Content(w.src)
	return []string{basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: text, Language: basetypes.LanguagePython, IsResolved: false}, w.em.ContextSnapshot())}
}

func (w *pyFlowWalker) pyCallExprTarget(node *sitter.Node) string {
	fn := node.ChildByFieldName("function")
	if fn == nil {
		return ""
	}
	switch fn.Type() {
	case "identifier":
		return strings.TrimSpace(fn.Content(w.src))
	case basetypes.MetaAttribute:
		nameNode := fn.ChildByFieldName("attribute")
		if nameNode != nil {
			return strings.TrimSpace(nameNode.Content(w.src))
		}
		return strings.TrimSpace(fn.Content(w.src))
	default:
		return strings.TrimSpace(fn.Content(w.src))
	}
}

func (w *pyFlowWalker) ensureLocalNode(name string, line, col int) string {
	id := basetypes.ToNodeIDWithContext(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, FilePath: w.filePath, IsResolved: true}, w.em.ContextSnapshot())
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	w.em.Result.AddNode(w.em.Node(tsemitter.NodeSpec{
		ID: id, Kind: basetypes.KindLocal, Name: name, FilePath: w.filePath,
		StartLine: line, StartCol: col, EndLine: line, EndCol: col + len(name), Language: basetypes.LanguagePython,
	}))
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: id, To: basetypes.ToNodeFromID(w.ownerID), Kind: basetypes.EdgeMemberOf,
		SourceFile: w.filePath, Line: line,
	}))
	return id
}

func (w *pyFlowWalker) emitValueFlow(fromID, toID string, line int) {
	if fromID == "" || toID == "" {
		return
	}
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: fromID, To: basetypes.ToNodeFromID(toID), Kind: basetypes.EdgeValueFlow,
		SourceFile: w.filePath, Line: line,
	}))
}

func (w *pyFlowWalker) handleReturnsToExpr(node *sitter.Node, localID string, line int) {
	if node == nil || localID == "" || node.Type() != "call" {
		return
	}
	callee := w.pyCallExprTarget(node)
	if callee == "" {
		return
	}
	calleeNode := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: callee, Language: basetypes.LanguagePython, IsResolved: false}
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: basetypes.ToNodeIDWithContext(calleeNode, w.em.ContextSnapshot()), To: basetypes.ToNodeFromID(localID),
		Kind: basetypes.EdgeReturnsTo, SourceFile: w.filePath, Line: line,
		Meta: map[string]any{basetypes.MetaCalleeTarget: callee},
	}))
}

func itoaPy(i int) string {
	if i == 0 {
		return "0"
	}
	d := i
	buf := ""
	for d > 0 {
		buf = string(rune('0'+d%10)) + buf
		d /= 10
	}
	return buf
}

func dedupePyStrings(list []string) []string {
	seen := make(map[string]struct{}, len(list))
	out := make([]string, 0, len(list))
	for _, s := range list {
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}
