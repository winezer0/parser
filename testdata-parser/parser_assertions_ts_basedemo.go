package testparser

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// ===================== TypeScript VulnScenarios Assertions =====================

// assertTSVulnRunner verifies iface/vuln_runner.ts.
func assertTSVulnRunner(t *testing.T, result *basetypes.ExtractionResult) {
	if n := findNode(result, basetypes.KindInterface, "VulnRunner"); n == nil {
		t.Error("ts: missing interface VulnRunner")
	}
}

// assertTSCmdExecInterfaceImpl verifies cmd_exec/interface_impl.ts.
func assertTSCmdExecInterfaceImpl(t *testing.T, result *basetypes.ExtractionResult) {
	if n := findNode(result, basetypes.KindType, "InterfaceImpl"); n == nil {
		t.Error("ts: missing type InterfaceImpl")
	}
	if n := findNode(result, basetypes.KindMethod, "run"); n == nil {
		t.Error("ts: missing method run in interface_impl.ts")
	} else {
		if metaStr(t, n, basetypes.MetaReceiver) != "InterfaceImpl" {
			t.Errorf("run receiver: want InterfaceImpl, got %v", n.Meta[basetypes.MetaReceiver])
		}
	}
	// Verify extends and implements edges.
	extends := findEdge(result, basetypes.EdgeExtends)
	implements := findEdge(result, basetypes.EdgeImplements)
	if len(extends) == 0 {
		t.Error("ts: interface_impl.ts: no extends edges")
	}
	if len(implements) == 0 {
		t.Error("ts: interface_impl.ts: no implements edges")
	}
}

// assertTSVulnChild verifies common/vuln_child.ts.
func assertTSVulnChild(t *testing.T, result *basetypes.ExtractionResult) {
	if n := findNode(result, basetypes.KindType, "VulnChild"); n == nil {
		t.Error("ts: missing type VulnChild")
	}
	if n := findNode(result, basetypes.KindMethod, "run"); n == nil {
		t.Error("ts: missing method run in vuln_child.ts")
	}
	// Verify extends edges.
	extends := findEdge(result, basetypes.EdgeExtends)
	if len(extends) == 0 {
		t.Error("ts: vuln_child.ts: no extends edges")
	}
}

// assertTSVulnParent verifies common/vuln_parent.ts.
func assertTSVulnParent(t *testing.T, result *basetypes.ExtractionResult) {
	if n := findNode(result, basetypes.KindType, "VulnParent"); n == nil {
		t.Error("ts: missing type VulnParent")
	}
	if n := findNode(result, basetypes.KindMethod, "exec"); n == nil {
		t.Error("ts: missing method exec in vuln_parent.ts")
	}
}

// assertTSFuncCall verifies func_call.ts.
func assertTSFuncCall(t *testing.T, result *basetypes.ExtractionResult) {
	for _, name := range []string{"runByChild", "runByInterface"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("ts: missing function %s", name)
		}
	}
	// Verify constructor calls.
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("ts: func_call.ts: no calls edges")
	}
	hasConstructor := false
	for _, c := range calls {
		if c.Meta != nil {
			if v, ok := c.Meta[basetypes.MetaIsConstructor].(bool); ok && v {
				hasConstructor = true
				break
			}
		}
	}
	if !hasConstructor {
		t.Error("ts: func_call.ts: no constructor call edge (new VulnChild / new InterfaceImpl)")
	}
}

// assertTSMain verifies main.ts.
func assertTSMain(t *testing.T, result *basetypes.ExtractionResult) {
	for _, name := range []string{"cmd", "mode"} {
		if n := findNode(result, basetypes.KindVariable, name); n == nil {
			t.Errorf("ts: missing variable %s", name)
		}
	}
	imports := findEdge(result, basetypes.EdgeImports)
	if len(imports) == 0 {
		t.Error("ts: main.ts: no imports edges")
	}
}
