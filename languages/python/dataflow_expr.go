package python

import (
	"fmt"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

const pyInlineCallResultName = "$call_result@%d:%d"

func (w *pyFlowWalker) exprSources(node *sitter.Node) []string {
	if node == nil {
		return nil
	}
	switch node.Type() {
	case "lambda":
		if id := pyClosureIDAt(node, w.em.Result); id != "" {
			return []string{id}
		}
		return nil
	case "identifier":
		name := strings.TrimSpace(node.Content(w.src))
		return append([]string(nil), w.scope.bindings[name]...)
	case basetypes.MetaAttribute:
		if access, ok := w.attributeLocation(node); ok {
			return []string{w.locationValues().Read(access)}
		}
		return nil
	case "call":
		callee := w.pyCallExprTarget(node)
		if callee != "" {
			result := w.ensureLocalNode(fmt.Sprintf(pyInlineCallResultName, node.StartByte(), node.EndByte()),
				basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row), basetypes.SourceColumnFromTreeSitterColumn(node.StartPoint().Column))
			w.recordPyCallResult(node, result, basetypes.SourceLineFromTreeSitterRow(node.StartPoint().Row))
			return []string{result}
		}
	case "integer", "float":
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: strings.TrimSpace(node.Content(w.src)), Language: basetypes.LanguagePython, IsResolved: false})}
	case "string", "concatenated_string":
		return w.pyStringLiteralSources(node)
	case "true":
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "true", Language: basetypes.LanguagePython, IsResolved: false})}
	case "false":
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "false", Language: basetypes.LanguagePython, IsResolved: false})}
	case "none":
		return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: "none", Language: basetypes.LanguagePython, IsResolved: false})}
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
		if node.NamedChildCount() != 3 {
			return nil
		}
		sources := append(w.exprSources(node.NamedChild(0)), w.exprSources(node.NamedChild(2))...)
		return dedupePyStrings(sources)
	case "list", "set", "tuple", "dictionary":
		var sources []string
		for i := 0; i < int(node.NamedChildCount()); i++ {
			sources = append(sources, w.exprSources(node.NamedChild(i))...)
		}
		return dedupePyStrings(sources)
	case "list_comprehension", "set_comprehension", "dictionary_comprehension":
		return w.pyComprehensionValueSources(node)
	case "generator_expression":
		if id := pyClosureIDAt(node, w.em.Result); id != "" {
			return []string{id}
		}
		return nil
	case "named_expression":
		val := node.ChildByFieldName("value")
		if val != nil {
			return w.exprSources(val)
		}
	case "await", "yield", "yield_from":
		if node.NamedChildCount() > 0 {
			return w.exprSources(node.NamedChild(0))
		}
	case operationSyntaxSubscript:
		if access, ok := w.attributeLocation(node); ok {
			return []string{w.locationValues().Read(access)}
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

// pyComprehensionValueSources excludes generator control inputs and local targets.
func (w *pyFlowWalker) pyComprehensionValueSources(node *sitter.Node) []string {
	body := node.ChildByFieldName("body")
	if body == nil {
		return nil
	}
	shadowed := map[string][]string{}
	for i := 0; i < int(node.NamedChildCount()); i++ {
		clause := node.NamedChild(i)
		if clause == nil || clause.Type() != "for_in_clause" {
			continue
		}
		left := clause.ChildByFieldName("left")
		walkPyNodes(left, func(target *sitter.Node) bool {
			if target.Type() == "identifier" {
				name := target.Content(w.src)
				if _, seen := shadowed[name]; !seen {
					shadowed[name] = w.scope.bindings[name]
					delete(w.scope.bindings, name)
				}
			}
			return true
		})
	}
	sources := w.exprSources(body)
	for name, binding := range shadowed {
		if binding != nil {
			w.scope.bindings[name] = binding
		}
	}
	return dedupePyStrings(sources)
}

// flowSources selects the expression sources permitted by the active flow mode.
func (w *pyFlowWalker) flowSources(node *sitter.Node) []string {
	if w.mode == pyFlowBase {
		return w.simpleExprSources(node)
	}
	if w.mode == pyFlowFull && w.facts != nil && w.facts.Collected && w.isSimpleFlowRoot(node) {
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
	case "identifier", basetypes.MetaAttribute, "lambda", "generator_expression":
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
	case "identifier", "integer", "float", "string", "concatenated_string", "true", "false", "none", "lambda", "generator_expression":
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
	return []string{w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindConstant, Name: text, Language: basetypes.LanguagePython, IsResolved: false})}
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
	id := w.em.ToNodeID(basetypes.ToNode{NodeKind: basetypes.KindLocal, Name: name, StartLine: line, StartCol: col, FilePath: w.filePath, IsResolved: true})
	if _, ok := w.emittedLocals[id]; ok {
		return id
	}
	w.emittedLocals[id] = struct{}{}
	w.em.Result.AddNode(w.em.Node(tsemitter.NodeSpec{OwnedByCurrentModule: true,
		ID: id, Kind: basetypes.KindLocal, Name: name, FilePath: w.filePath,
		StartLine: line, StartCol: col, EndLine: line, EndCol: col + len(name), Language: basetypes.LanguagePython,
	}))
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: id, To: basetypes.ToNodeFromID(w.ownerID), Kind: basetypes.EdgeMemberOf,
		SourceFile: w.filePath, Line: line,
	}))
	return id
}

func (w *pyFlowWalker) emitValueFlow(fromID, toID string, line, col int) {
	if fromID == "" || toID == "" {
		return
	}
	w.em.Result.AddEdge(w.em.Edge(tsemitter.EdgeSpec{
		From: fromID, To: basetypes.ToNodeFromID(toID), Kind: basetypes.EdgeValueFlow,
		SourceFile: w.filePath, Line: line, SourceCol: col,
	}))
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
