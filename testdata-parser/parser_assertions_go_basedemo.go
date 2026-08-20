package testparser

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// ===================== Go VulnScenarios Assertions =====================

// assertGoCmdExecInterfaceImpl verifies cmd_exec/interface_impl.go.
func assertGoCmdExecInterfaceImpl(t *testing.T, result *basetypes.ExtractionResult) {
	// Verify types.
	if n := findNode(result, basetypes.KindType, "InterfaceImpl"); n == nil {
		t.Error("go: missing type InterfaceImpl")
	}
	// Verify fields.
	if n := findNode(result, basetypes.KindField, "VulnChild"); n == nil {
		t.Error("go: missing field VulnChild in InterfaceImpl")
	}
	// Verify methods.
	if n := findNode(result, basetypes.KindMethod, "Run"); n == nil {
		t.Error("go: missing method Run in interface_impl.go")
	} else {
		if metaStr(t, n, basetypes.MetaReceiver) != "InterfaceImpl" {
			t.Errorf("Run receiver: want InterfaceImpl, got %v", n.Meta[basetypes.MetaReceiver])
		}
		if n.ArgCount == nil || !n.ArgCount.Contains(1) {
			t.Errorf("Run ArgCount: want 1, got %#v", n.ArgCount)
		}
	}

	// Verify parameters.
	params := findNodeKind(result, basetypes.KindParam)
	if len(params) == 0 {
		t.Error("go: interface_impl.go: no param nodes")
	}

	// Verify call edges.
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("go: vuln_child.go: no calls edges")
	}

	// Verify composes edges (struct embedding).
	composes := findEdge(result, basetypes.EdgeComposes)
	if len(composes) == 0 {
		t.Error("go: interface_impl.go: no composes edges")
	}
}

// assertGoVulnChild verifies common/vuln_child.go.
func assertGoVulnChild(t *testing.T, result *basetypes.ExtractionResult) {
	for _, name := range []string{"VulnChild"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("go: missing type %s", name)
		}
	}
	if n := findNode(result, basetypes.KindMethod, "Run"); n == nil {
		t.Error("go: missing method Run in vuln_child.go")
	} else {
		if metaStr(t, n, basetypes.MetaReceiver) != "VulnChild" {
			t.Errorf("Run receiver: want VulnChild, got %v", n.Meta[basetypes.MetaReceiver])
		}
	}
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("go: vuln_child.go: no calls edges")
	}
}

// assertGoVulnParent verifies common/vuln_parent.go.
func assertGoVulnParent(t *testing.T, result *basetypes.ExtractionResult) {
	if n := findNode(result, basetypes.KindType, "VulnParent"); n == nil {
		t.Error("go: missing type VulnParent")
	}
	if n := findNode(result, basetypes.KindMethod, "Exec"); n == nil {
		t.Error("go: missing method Exec in vuln_parent.go")
	} else {
		if metaStr(t, n, basetypes.MetaReceiver) != "VulnParent" {
			t.Errorf("Exec receiver: want VulnParent, got %v", n.Meta[basetypes.MetaReceiver])
		}
	}
	if n := findNode(result, basetypes.KindLocal, "out"); n == nil {
		t.Error("go: missing local variable out in vuln_parent.go")
	}
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("go: vuln_parent.go: no calls edges")
	}
}

// assertGoFuncCall verifies func_call.go.
func assertGoFuncCall(t *testing.T, result *basetypes.ExtractionResult) {
	for _, name := range []string{"RunByChild", "RunByInterface"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("go: missing function %s", name)
		}
	}
	if n := findNode(result, basetypes.KindVariable, "runner"); n == nil {
		t.Error("go: missing variable runner in func_call.go")
	}
	// Verify imports.
	imports := findNodeKind(result, basetypes.KindImport)
	if len(imports) == 0 {
		t.Error("go: func_call.go: no import nodes")
	}
	// Verify call edges.
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("go: func_call.go: no calls edges")
	}
	// Verify instantiates edges.
	instantiates := findEdge(result, basetypes.EdgeInstantiates)
	if len(instantiates) == 0 {
		t.Error("go: func_call.go: no instantiates edges")
	}
	// Verify cross-file call edges use UNRS format.
	assertUNRSFormat(t, result, basetypes.EdgeCalls, 1)
}

// assertGoVulnRunner verifies iface/vuln_runner.go.
func assertGoVulnRunner(t *testing.T, result *basetypes.ExtractionResult) {
	if n := findNode(result, basetypes.KindInterface, "VulnRunner"); n == nil {
		t.Error("go: missing interface VulnRunner")
	} else {
		methods := n.Meta[basetypes.MetaMethods]
		if !hasMethodsMetadata(methods) {
			t.Error("VulnRunner methods list is empty")
		}
	}
}

func hasMethodsMetadata(value any) bool {
	switch methods := value.(type) {
	case []string:
		return len(methods) > 0
	case []any:
		return len(methods) > 0
	default:
		return false
	}
}

// assertGoMain verifies main.go.
func assertGoMain(t *testing.T, result *basetypes.ExtractionResult) {
	for _, name := range []string{"main", "execHandler"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("go: missing function %s", name)
		}
	}
	params := findNodeKind(result, basetypes.KindParam)
	if len(params) == 0 {
		t.Error("go: main.go: no param nodes")
	}
	locals := findNodeKind(result, basetypes.KindLocal)
	if len(locals) == 0 {
		t.Error("go: main.go: no local variable nodes")
	}
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("go: main.go: no calls edges")
	}
}

// ===================== Negative Test Assertions =====================

// assertGoNegativeTest verifies that the Go parser does not extract code from strings or comments.
func assertGoNegativeTest(t *testing.T, result *basetypes.ExtractionResult) {
	// Functions inside strings should not be extracted.
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "hiddenFunc" {
			t.Fatal("hiddenFunc from string literal should NOT be extracted")
		}
		if n.Kind == basetypes.KindFunction && n.Name == "commentFunc" {
			t.Fatal("commentFunc from comment should NOT be extracted")
		}
		if n.Kind == basetypes.KindType && n.Name == "CommentType" {
			t.Fatal("CommentType from comment should NOT be extracted")
		}
	}

	// Positive verification: realFunc should be present.
	found := false
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindFunction && n.Name == "realFunc" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected realFunc to be extracted")
	}
}
