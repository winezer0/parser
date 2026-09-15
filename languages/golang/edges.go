package golang

import (
	"bytes"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// goFuncBody gets the function body node
func goFuncBody(declNode *sitter.Node) *sitter.Node {
	if declNode == nil {
		return nil
	}
	return declNode.ChildByFieldName("body")
}

// goFuncSingleReturnLiteral checks whether the function body is a single return string literal
func goFuncSingleReturnLiteral(declNode *sitter.Node, src []byte) (string, bool) {
	if declNode == nil {
		return "", false
	}
	body := declNode.ChildByFieldName("body")
	if body == nil || body.Type() != "block" {
		return "", false
	}
	stmtParent := body
	if body.NamedChildCount() == 1 {
		if only := body.NamedChild(0); only != nil && only.Type() == "statement_list" {
			stmtParent = only
		}
	}
	var ret *sitter.Node
	stmts := 0
	for i := 0; i < int(stmtParent.NamedChildCount()); i++ {
		c := stmtParent.NamedChild(i)
		if c == nil || c.Type() == "comment" {
			continue
		}
		stmts++
		if c.Type() == "return_statement" {
			ret = c
		}
	}
	if stmts != 1 || ret == nil {
		return "", false
	}
	var expr *sitter.Node
	for i := 0; i < int(ret.NamedChildCount()); i++ {
		n := ret.NamedChild(i)
		if n == nil {
			continue
		}
		if n.Type() == "expression_list" {
			if n.NamedChildCount() != 1 {
				return "", false
			}
			expr = n.NamedChild(0)
		} else {
			expr = n
		}
	}
	if expr == nil {
		return "", false
	}
	switch expr.Type() {
	case "interpreted_string_literal", "raw_string_literal":
		t := expr.Content(src)
		if len(t) >= 2 && (t[0] == '"' || t[0] == '`') {
			return t[1 : len(t)-1], true
		}
		return t, true
	}
	return "", false
}

// recordShortVarType records type inference of short variable declarations
func (h *GoHandler) recordShortVarType(m prequery.QueryResult, src []byte, tenv typeEnv, imports map[string]string, state *goQueryState) {
	nameCap := m.Captures["svar.name"]
	if nameCap == nil || nameCap.Text == "" || nameCap.Text == "_" {
		return
	}
	valueCap := m.Captures["svar.value"]
	if valueCap == nil || valueCap.Node == nil {
		return
	}
	position := goBindingPosition(nameCap.Node)
	typeName := inferTypeFromGoExprAtPosition(valueCap.Node, src, tenv, imports, position)
	if typeName != "" {
		tenv[nameCap.Text] = typeName
		if state != nil {
			state.localTypes = append(state.localTypes, newGoTypeBinding(nameCap.Text, typeName, nameCap.Node))
		}
	}
}

// goBindingPosition returns the positional result slot for a declaration name.
func goBindingPosition(node *sitter.Node) int {
	if node == nil || node.Parent() == nil || node.Parent().Type() != "expression_list" {
		return 0
	}
	parent := node.Parent()
	for index := 0; index < int(parent.NamedChildCount()); index++ {
		if node.Equal(parent.NamedChild(index)) {
			return index
		}
	}
	return 0
}

// isFirstGoBindingName reports whether an identifier occupies the primary result slot.
func isFirstGoBindingName(node *sitter.Node) bool {
	return goBindingPosition(node) == 0
}

// emitGoThrowsEdges emits throws edges (using ToNode)
func (h *GoHandler) emitGoThrowsEdges(node *basetypes.Node, resultCap *prequery.CapturedNode, filePath string, em *tsemitter.NodeEmitter) {
	if resultCap == nil || resultCap.Text == "" {
		return
	}
	errType := parseLastReturnTypeForError(resultCap.Text)
	if errType == "" {
		return
	}
	if node.Meta == nil {
		node.Meta = map[string]any{}
	}
	node.Meta[basetypes.MetaThrowsError] = true
	toNode := basetypes.ToNode{NodeKind: basetypes.KindType, Name: errType, Language: basetypes.LanguageGo, IsResolved: false}
	edge := em.Edge(tsemitter.EdgeSpec{From: node.ID, To: toNode, Kind: basetypes.EdgeThrows, Line: node.StartLine, Origin: basetypes.OriginASTInferred, Classification: basetypes.TargetClassification{

		// recordGoGRPCStubVar records gRPC stub variables
		State: basetypes.ResolutionUnresolved}})

	em.Result.AddEdge(edge)
}

func (h *GoHandler) recordGoGRPCStubVar(m prequery.QueryResult, src []byte, grpcStubVars map[string]string) {
	nameCap := m.Captures["svar.name"]
	valueCap := m.Captures["svar.value"]
	if nameCap == nil || valueCap == nil || valueCap.Node == nil {
		return
	}
	if valueCap.Node.Type() == "call_expression" {
		funcNode := valueCap.Node.ChildByFieldName("function")
		if funcNode != nil && funcNode.Type() == "selector_expression" {
			field := funcNode.ChildByFieldName("field")
			if field != nil {
				name := field.Content(src)
				if strings.HasPrefix(name, "New") && strings.HasSuffix(name, "Client") {
					svc := strings.TrimPrefix(name, "New")
					svc = strings.TrimSuffix(svc, "Client")
					grpcStubVars[nameCap.Text] = svc
				}
			}
		}
	}
}

// goGRPCStubService checks whether the selector call is a gRPC stub call
func goGRPCStubService(c goDeferredCall, grpcStubVars map[string]string) (string, bool) {
	if !c.isSelector {
		return "", false
	}
	svc, ok := grpcStubVars[c.receiver]
	if !ok {
		return "", false
	}
	return svc, true
}

// ownReceiverField checks whether the receiver is a reference to its own field
func ownReceiverField(receiver, recvName string) (string, bool) {
	if !strings.HasPrefix(receiver, recvName+".") {
		return "", false
	}
	field := strings.TrimPrefix(receiver, recvName+".")
	if strings.Contains(field, ".") || strings.Contains(field, "(") {
		return "", false
	}
	return field, true
}

// goConstLiteralValue extracts a string or numeric literal value from a const_spec
func goConstLiteralValue(constSpec *sitter.Node, name string, src []byte) (string, bool) {
	if constSpec == nil {
		return "", false
	}
	spec := constSpec
	if spec.Type() != "const_spec" {
		var found, only *sitter.Node
		count := 0
		for i := 0; i < int(spec.NamedChildCount()); i++ {
			c := spec.NamedChild(i)
			if c == nil || c.Type() != "const_spec" {
				continue
			}
			count++
			only = c
			if nameNode := c.ChildByFieldName("name"); nameNode != nil && nameNode.Content(src) == name {
				found = c
				break
			}
		}
		switch {
		case found != nil:
			spec = found
		case count == 1 && only != nil:
			spec = only
		default:
			return "", false
		}
	}
	valueList := spec.ChildByFieldName("value")
	if valueList == nil || valueList.NamedChildCount() != 1 {
		return "", false
	}
	v := valueList.NamedChild(0)
	if v == nil {
		return "", false
	}
	switch v.Type() {
	case "interpreted_string_literal", "raw_string_literal":
		return goTemporalNameFromExpr(v, src), true
	case "int_literal", "float_literal":
		return v.Content(src), true
	}
	return "", false
}

// goConstRefName extracts the target constant name of the constant alias
func goConstRefName(constSpec *sitter.Node, name string, src []byte) (string, bool) {
	if constSpec == nil {
		return "", false
	}
	for i := 0; i < int(constSpec.NamedChildCount()); i++ {
		spec := constSpec.NamedChild(i)
		if spec == nil || spec.Type() != "const_spec" {
			continue
		}
		nameNode := spec.ChildByFieldName("name")
		if nameNode == nil || nameNode.Content(src) != name {
			continue
		}
		val := spec.ChildByFieldName("value")
		if val == nil {
			return "", false
		}
		expr := val
		if val.Type() == "expression_list" {
			expr = val.NamedChild(0)
		}
		if expr == nil || expr.Type() != "identifier" {
			return "", false
		}
		ref := expr.Content(src)
		if ref == "" || ref == name {
			return "", false
		}
		return ref, true
	}
	return "", false
}

// scanGoPragmas Scan Go pragma comments
// Look for //go:xxx directives before function/method definition lines and log to Meta[basetypes.MetaPragmas]
func (h *GoHandler) scanGoPragmas(src []byte, line int, node *basetypes.Node) {
	if node.Meta == nil {
		node.Meta = map[string]any{}
	}
	lines := bytes.Split(src, []byte("\n"))
	// Scan upward starting from line-1 and collect consecutive //go: comments
	// line is 0-based, the line where the function is defined
	var pragmas []string
	for i := line - 1; i >= 0; i-- {
		if i >= len(lines) {
			continue
		}
		trimmed := bytes.TrimSpace(lines[i])
		if len(trimmed) == 0 {
			break
		}
		if bytes.HasPrefix(trimmed, []byte("//go:")) {
			directive := strings.TrimSpace(string(trimmed[5:]))
			if directive != "" {
				pragmas = append(pragmas, directive)
			}
		} else if bytes.HasPrefix(trimmed, []byte("//")) || bytes.HasPrefix(trimmed, []byte("/*")) {
			// Regular comment — keep scanning (pragmas are usually on consecutive comment lines)
			continue
		} else {
			break
		}
	}
	if len(pragmas) > 0 {
		// Reverse so they are in source order (we scanned upward)
		for i, j := 0, len(pragmas)-1; i < j; i, j = i+1, j-1 {
			pragmas[i], pragmas[j] = pragmas[j], pragmas[i]
		}
		node.Meta[basetypes.MetaPragmas] = pragmas
	}
}

// resolveConstAliasChain constant alias chain fixed-length point resolution
// const X = Y, Y = "literal" → the value of X is directly parsed to "literal"
// Called at the end of emitConst to ensure that the constant alias chain in the same file can be resolved to the final literal
func (h *GoHandler) resolveConstAliasChain(result *basetypes.ExtractionResult) {
	if len(result.ConstValues) < 2 {
		return
	}
	// Build NodeID → ConstValue index
	byID := make(map[string]*basetypes.ConstValue, len(result.ConstValues))
	for i := range result.ConstValues {
		byID[result.ConstValues[i].NodeID] = result.ConstValues[i]
	}
	// Build Name → NodeID index (constant name search within the same file)
	nameToID := make(map[string]string)
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindConstant {
			nameToID[n.Name] = n.ID
		}
	}
	// Fixed-length point iteration, up to 10 rounds to prevent endless loops of circular references
	for iter := 0; iter < 10; iter++ {
		changed := false
		for _, cv := range result.ConstValues {
			if !isConstRefName(cv.Value) {
				continue
			}
			targetID, ok := nameToID[cv.Value]
			if !ok {
				continue
			}
			target, ok := byID[targetID]
			if !ok || isConstRefName(target.Value) {
				continue
			}
			cv.Value = target.Value
			changed = true
		}
		if !changed {
			break
		}
	}
}

// isConstRefName determines whether the value is a constant reference name (non-literal value)
func isConstRefName(v string) bool {
	if len(v) == 0 {
		return false
	}
	if v[0] == '"' || v[0] == '\'' {
		return false
	}
	if v[0] >= '0' && v[0] <= '9' {
		return false
	}
	if v == "true" || v == "false" {
		return false
	}
	return true
}
