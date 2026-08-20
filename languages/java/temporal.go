package java

import (
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/langutils"
	"github.com/winezer0/parser/tsemitter"
	sitter "github.com/winezer0/parser/tsitter"
)

// javaTemporalStartWorkflowName detects Temporal workflow start invocation
// Recognizes two stub factory patterns:
//   - client.newWorkflowStub(OrderWorkflow.class, options)   → "OrderWorkflow"
//   - client.newUntypedWorkflowStub("OrderWorkflow")         → "OrderWorkflow"
func javaTemporalStartWorkflowName(callNode *sitter.Node, method string, src []byte) string {
	switch method {
	case "newWorkflowStub", "newUntypedWorkflowStub":
	default:
		return ""
	}
	if callNode == nil {
		return ""
	}
	args := callNode.ChildByFieldName("arguments")
	if args == nil {
		return ""
	}
	var first *sitter.Node
	for i := 0; i < int(args.NamedChildCount()); i++ {
		if c := args.NamedChild(i); c != nil {
			first = c
			break
		}
	}
	if first == nil {
		return ""
	}
	text := first.Content(src)
	// `OrderWorkflow.class` / `com.example.OrderWorkflow.class`
	if strings.HasSuffix(text, ".class") {
		return javaSimpleTypeName(strings.TrimSuffix(text, ".class"))
	}
	// `"OrderWorkflow"` — untyped stub uses string naming
	if first.Type() == "string_literal" {
		return strings.Trim(text, `"`)
	}
	return ""
}

// javaSimpleTypeName extracts the simple name from a qualified type name
// e.g.: com.example.Foo → Foo
func javaSimpleTypeName(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return name
}

// javaTemporalSignalQuery detects Temporal signal/query calls
// Recognizes two patterns:
//   - stub.signal("signalName", arg)
//   - stub.query("queryType", ResultClass, arg)
func javaTemporalSignalQuery(callNode *sitter.Node, method string, src []byte) (kind, name string) {
	switch method {
	case "signal":
		kind = "signal"
	case "query":
		kind = "query"
	default:
		return "", ""
	}
	if callNode == nil {
		return "", ""
	}
	args := callNode.ChildByFieldName("arguments")
	if args == nil {
		return "", ""
	}
	var first *sitter.Node
	for i := 0; i < int(args.NamedChildCount()); i++ {
		if c := args.NamedChild(i); c != nil {
			first = c
			break
		}
	}
	if first == nil || first.Type() != "string_literal" {
		return "", ""
	}
	return kind, strings.Trim(first.Content(src), `"`)
}

// --- Temporal Invoker Detection System ---

// javaInvokerDefaultMethods built-in invoker dispatch method set
var javaInvokerDefaultMethods = map[string]bool{
	"invokeAsync":     true,
	"invokeSync":      true,
	"signalWithStart": true,
}

// javaInvokerKind maps known invoker methods to dispatch type and parameter positions
func javaInvokerKind(method string) (kind string, namePos int, signalNamePos int, ok bool) {
	switch method {
	case "invokeAsync", "invokeSync":
		return "workflow", 0, -1, true
	case "signalWithStart":
		return "workflow", 2, 0, true
	}
	return "", 0, -1, false
}

// isInvokerMethod checks if the method name is a configured invoker dispatch method
func (h *JavaHandler) isInvokerMethod(name string) bool {
	if h.javaInvokerMethods != nil {
		return h.javaInvokerMethods[name]
	}
	return javaInvokerDefaultMethods[name]
}

// emitJavaTemporalInvoker identifies Temporal dispatch via configured invokers
// Returns true if stub edge was emitted (caller should skip generic call edge)
func (h *JavaHandler) emitJavaTemporalInvoker(c javaDeferredCall, callerID string, tenv typeEnv, valueFields map[string]string, src []byte, em *tsemitter.NodeEmitter) bool {
	filePath := em.FilePath
	result := em.Result
	pc := em.Context
	if len(h.javaInvokers) == 0 || !c.isSelector || c.callNode == nil {
		return false
	}
	if !h.isInvokerMethod(c.name) {
		return false
	}
	recvType, ok := tenv[c.receiver]
	if !ok || !h.javaInvokers[simpleJavaTypeName(recvType)] {
		return false
	}
	kind, namePos, signalNamePos, ok := javaInvokerKind(c.name)
	if !ok {
		kind, namePos, signalNamePos = "workflow", 0, -1
	}
	args := c.callNode.ChildByFieldName("arguments")
	name, source, envKey, ok := javaInvokerDispatchName(javaArgAt(args, namePos), valueFields, src)
	if !ok || name == "" {
		return false
	}

	meta := map[string]any{
		basetypes.MetaTemporalKind:  kind,
		basetypes.MetaTemporalName:  name,
		basetypes.MetaCrossLanguage: true,
	}
	switch source {
	case "const_ref":
		meta[basetypes.MetaTemporalNameOrigin] = "env_default"
		meta[basetypes.MetaTemporalEnvSource] = "const_ref"
	case "heuristic", "variable":
		meta[basetypes.MetaTemporalNameOrigin] = "env_default"
		meta[basetypes.MetaTemporalEnvSource] = "heuristic"
		if envKey != "" {
			meta[basetypes.MetaTemporalEnvKey] = envKey
		}
	default:
	}
	if signalNamePos >= 0 {
		if sn, _, _, okSig := javaInvokerDispatchName(javaArgAt(args, signalNamePos), valueFields, src); okSig && sn != "" {
			meta[basetypes.MetaTemporalSignalName] = sn
		}
	}
	edge := &basetypes.Edge{
		From:       callerID,
		To:         temporalJavaStubPlaceholder(kind, name, pc),
		Kind:       basetypes.EdgeCalls,
		SourceFile: filePath,
		Line:       c.line,
		Origin:     basetypes.OriginASTResolved,
		Vias:       []string{basetypes.ViaTemporalStub},
		Meta:       meta,
	}
	result.AddEdge(em.PrepareEdge(edge))
	return true
}

// temporalJavaStubPlaceholder generates a Temporal stub placeholder
func temporalJavaStubPlaceholder(kind, name string, pc *basetypes.ParserContext) string {
	return basetypes.ToNodeIDWithContext(
		basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: name, QualName: "temporal::" + kind, IsResolved: false},
		pc,
	)
}

// javaInvokerDispatchName extracts workflow/activity name from invoker parameters
// Priority: string literal (exact) → constant reference (const_ref) → variable
func javaInvokerDispatchName(arg *sitter.Node, valueFields map[string]string, src []byte) (name, source, envKey string, ok bool) {
	if arg == nil {
		return "", "", "", false
	}
	switch arg.Type() {
	case "string_literal":
		if v := javaStringLiteralText(arg, src); v != "" {
			return v, "exact", "", true
		}
	case "field_access":
		if f := arg.ChildByFieldName("field"); f != nil {
			return f.Content(src), "const_ref", "", true
		}
	case "identifier":
		n := arg.Content(src)
		if def, has := valueFields[n]; has && def != "" {
			return def, "heuristic", "", true
		}
		if isJavaConstName(n) {
			return n, "const_ref", "", true
		}
		return n, "variable", "", true
	case "method_invocation":
		return javaEnvPropertyName(arg, src)
	}
	return "", "", "", false
}

// javaCollectValueFields scans buffered field declarations to collect @Value("${key:Default}") defaults
func javaCollectValueFields(varBuf []javaDeferredVar, src []byte) map[string]string {
	out := map[string]string{}
	for _, v := range varBuf {
		if v.isLocal || v.defNode == nil {
			continue
		}
		if def, ok := javaFieldValueDefault(v.defNode, src); ok {
			out[v.name] = def
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// javaFieldValueDefault returns the default value from @Value("${...:Default}") on a field declaration
func javaFieldValueDefault(fieldDecl *sitter.Node, src []byte) (string, bool) {
	var def string
	var found bool
	langutils.WalkNodes(fieldDecl, func(n *sitter.Node) {
		if found || n == nil {
			return
		}
		if n.Type() != "annotation" && n.Type() != "marker_annotation" {
			return
		}
		nameNode := n.ChildByFieldName("name")
		if nameNode == nil || nameNode.Content(src) != "Value" {
			return
		}
		langutils.WalkNodes(n, func(c *sitter.Node) {
			if found || c == nil || c.Type() != "string_literal" {
				return
			}
			if d, ok := javaSpelDefault(javaStringLiteralText(c, src)); ok {
				def, found = d, true
			}
		})
	})
	return def, found
}

// javaSpelDefault extracts the default value from a Spring SpEL expression ${prop.name:Default}
func javaSpelDefault(spel string) (string, bool) {
	s := strings.TrimSpace(spel)
	if !strings.HasPrefix(s, "${") || !strings.HasSuffix(s, "}") {
		return "", false
	}
	inner := s[2 : len(s)-1]
	if i := strings.IndexByte(inner, ':'); i >= 0 {
		if d := strings.TrimSpace(inner[i+1:]); d != "" {
			return d, true
		}
	}
	return "", false
}

// javaEnvPropertyName identifies env/config read calls and returns the default value
func javaEnvPropertyName(call *sitter.Node, src []byte) (name, source, envKey string, ok bool) {
	mname := ""
	if nf := call.ChildByFieldName("name"); nf != nil {
		mname = nf.Content(src)
	}
	switch mname {
	case "getProperty", "getRequiredProperty", "getEnv", "getOrDefault", "getString":
	default:
		return "", "", "", false
	}
	args := call.ChildByFieldName("arguments")
	key := javaStringArgAt(args, 0, src)
	def := javaStringArgAt(args, 1, src)
	if def != "" {
		return def, "heuristic", key, true
	}
	if key != "" {
		return key, "heuristic", key, true
	}
	return "", "", "", false
}

// javaArgAt returns the parameter node at the specified position in the argument list
func javaArgAt(args *sitter.Node, pos int) *sitter.Node {
	if args == nil || pos < 0 || pos >= int(args.NamedChildCount()) {
		return nil
	}
	return args.NamedChild(pos)
}

// javaStringArgAt returns the string literal value of the parameter at the specified position
func javaStringArgAt(args *sitter.Node, pos int, src []byte) string {
	a := javaArgAt(args, pos)
	if a == nil || a.Type() != "string_literal" {
		return ""
	}
	return javaStringLiteralText(a, src)
}

// isJavaConstName checks if an identifier follows Java ALL_CAPS constant naming convention
func isJavaConstName(s string) bool {
	if s == "" {
		return false
	}
	hasLetter := false
	for _, r := range s {
		switch {
		case r >= 'A' && r <= 'Z':
			hasLetter = true
		case (r >= '0' && r <= '9') || r == '_':
		default:
			return false
		}
	}
	return hasLetter
}

// simpleJavaTypeName simplifies a (possibly qualified/generic) type name to a simple class name
// e.g.: com.x.Invoker<T> → Invoker
func simpleJavaTypeName(t string) string {
	if i := strings.IndexByte(t, '<'); i >= 0 {
		t = t[:i]
	}
	if i := strings.LastIndexByte(t, '.'); i >= 0 {
		t = t[i+1:]
	}
	return strings.TrimSpace(t)
}
