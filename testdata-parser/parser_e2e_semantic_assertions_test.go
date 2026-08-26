package testparser

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

func init() {
	assertionRegistry["java/FuncCall.java"] = assertJavaFuncCallE2E
	assertionRegistry["java/cmd_exec/CmdController.java"] = assertJavaCmdControllerE2E
	assertionRegistry["python/func_call.py"] = assertPythonFuncCallE2E
	assertionRegistry["python/main.py"] = assertPythonMainE2E
	assertionRegistry["pyfulldemo/pyfulldemo.py"] = assertPythonFullDemoE2E
	assertionRegistry["kotlin/FuncCall.kt"] = assertKotlinFuncCallE2E
	assertionRegistry["kotlin/main.kt"] = assertKotlinMainE2E
	assertionRegistry["php/FuncCall.php"] = assertPHPFuncCallE2E
	assertionRegistry["php/common/VulnParent.php"] = assertPHPVulnParentE2E
	assertionRegistry["rust/func_call.rs"] = assertRustFuncCallE2E
	assertionRegistry["rust/main.rs"] = assertRustMainE2E
}

func assertJavaFuncCallE2E(t *testing.T, result *basetypes.ExtractionResult) {
	runByChild := e2eRequireNode(t, result, basetypes.KindMethod, "runByChild")
	e2eRequireMeta(t, runByChild.Meta, basetypes.MetaReturnType, "String")
	e2eRequireStdNode(t, result, basetypes.KindType, "String")
	e2eRequireImportSource(t, result, "testdata/java/cmd_exec/InterfaceImpl", basetypes.ModuleUnknown)
	e2eRequireEdgeToName(t, result, basetypes.EdgeReturns, runByChild.ID, basetypes.KindType, "String")
	e2eRequireResolverEdgeTo(t, result, basetypes.EdgeCalls, basetypes.KindMethod, "run")
}

func assertJavaCmdControllerE2E(t *testing.T, result *basetypes.ExtractionResult) {
	event := e2eRequireNode(t, result, basetypes.KindEvent, "/exec")
	e2eRequireMeta(t, event.Meta, basetypes.MetaFramework, "spring")
	e2eRequireMeta(t, event.Meta, basetypes.MetaHTTPMethod, "GET")
	e2eRequireStdNode(t, result, basetypes.KindFunction, "equals")
	field := e2eRequireNode(t, result, basetypes.KindField, "funcCall")
	e2eRequireMeta(t, field.Meta, basetypes.MetaFieldType, "FuncCall")
	e2eRequireResolverEdgeTo(t, result, basetypes.EdgeCalls, basetypes.KindMethod, "runByInterface")
}

func assertPythonFuncCallE2E(t *testing.T, result *basetypes.ExtractionResult) {
	e2eRequireImportSource(t, result, ".common.vuln_child", basetypes.ModuleLocalProject)
	e2eRequireStdNode(t, result, basetypes.KindType, "any")
	e2eRequireStdNode(t, result, basetypes.KindType, "str")
	host := e2eRequireNode(t, result, basetypes.KindField, "host")
	e2eRequireMeta(t, host.Meta, basetypes.MetaReceiverType, "ConfigReader")
	e2eRequireMeta(t, host.Meta, basetypes.MetaSource, "local")
	e2eRequireInlineConst(t, result, "\"localhost\"")
	e2eRequireEdgeToName(t, result, basetypes.EdgeReads, "", basetypes.KindField, "host")
	e2eRequireResolverEdgeTo(t, result, basetypes.EdgeCalls, basetypes.KindMethod, "run")
}

func assertPythonMainE2E(t *testing.T, result *basetypes.ExtractionResult) {
	e2eRequireImportSource(t, result, "sys", basetypes.ModuleStandardLibrary)
	e2eRequireImportSource(t, result, "func_call", basetypes.ModuleDependency)
	e2eRequireResolverEdgeTo(t, result, basetypes.EdgeImports, basetypes.KindImport, "run_by_child")
}

func assertPythonFullDemoE2E(t *testing.T, result *basetypes.ExtractionResult) {
	e2eRequireStdNode(t, result, basetypes.KindType, "ValueError")
	e2eRequireEdgeToName(t, result, basetypes.EdgeThrows, "", basetypes.KindType, "ValueError")
	e2eRequireEdgeToName(t, result, basetypes.EdgeCalls, "", basetypes.KindType, "ValueError")
	e2eRequireResolverEdgeTo(t, result, basetypes.EdgeCalls, basetypes.KindMethod, "get")
}

func assertKotlinFuncCallE2E(t *testing.T, result *basetypes.ExtractionResult) {
	e2eRequireImportSource(t, result, "VulnRunner", basetypes.ModuleUnknown)
	e2eRequireStdNode(t, result, basetypes.KindType, "String")
	field := e2eRequireNode(t, result, basetypes.KindField, "runner")
	e2eRequireMeta(t, field.Meta, basetypes.MetaReceiver, "FuncCall")
	e2eRequireResolverEdgeTo(t, result, basetypes.EdgeTypedAs, basetypes.KindType, "VulnRunner")
	e2eRequireResolverEdgeTo(t, result, basetypes.EdgeCalls, basetypes.KindMethod, "run")
}

func assertKotlinMainE2E(t *testing.T, result *basetypes.ExtractionResult) {
	e2eRequireStdNode(t, result, basetypes.KindFunction, "getOrElse")
	e2eRequireStdNode(t, result, basetypes.KindFunction, "println")
	e2eRequireEdgeToName(t, result, basetypes.EdgeValueFlow, "", basetypes.KindLocal, "cmd")
	e2eRequireResolverEdgeTo(t, result, basetypes.EdgeCalls, basetypes.KindMethod, "runByInterface")
}

func assertPHPFuncCallE2E(t *testing.T, result *basetypes.ExtractionResult) {
	e2eRequireImportSource(t, result, "/cmd_exec/InterfaceImpl.php", basetypes.ModuleLocalProject)
	e2eRequireStdNode(t, result, basetypes.KindType, "string")
	runByChild := e2eRequireNode(t, result, basetypes.KindMethod, "runByChild")
	e2eRequireMeta(t, runByChild.Meta, basetypes.MetaReturnType, "string")
	e2eRequireEdgeToName(t, result, basetypes.EdgeReturns, runByChild.ID, basetypes.KindType, "string")
	e2eRequireResolverEdgeTo(t, result, basetypes.EdgeCalls, basetypes.KindMethod, "run")
}

func assertPHPVulnParentE2E(t *testing.T, result *basetypes.ExtractionResult) {
	e2eRequireStdNode(t, result, basetypes.KindFunction, "shell_exec")
	e2eRequireStdNode(t, result, basetypes.KindType, "string")
	e2eRequireInlineConst(t, result, "''")
	e2eRequireEdgeToName(t, result, basetypes.EdgeCalls, "", basetypes.KindFunction, "shell_exec")
	e2eRequireEdgeToName(t, result, basetypes.EdgeArgOf, "", basetypes.KindFunction, "shell_exec")
}

func assertRustFuncCallE2E(t *testing.T, result *basetypes.ExtractionResult) {
	e2eRequireImportSource(t, result, "VulnChild", basetypes.ModuleLocalProject)
	e2eRequireStdNode(t, result, basetypes.KindType, "u16")
	e2eRequireStdNode(t, result, basetypes.KindFunction, "to_string")
	host := e2eRequireNode(t, result, basetypes.KindField, "host")
	e2eRequireMeta(t, host.Meta, basetypes.MetaFieldType, "String")
	e2eRequireEdgeToName(t, result, basetypes.EdgeReads, "", basetypes.KindField, "host")
	e2eRequireEdgeToName(t, result, basetypes.EdgeWrites, "", basetypes.KindField, "port")
	e2eRequireResolverEdgeTo(t, result, basetypes.EdgeReturns, basetypes.KindType, "Self")
}

func assertRustMainE2E(t *testing.T, result *basetypes.ExtractionResult) {
	e2eRequireImportSource(t, result, "env", basetypes.ModuleStandardLibrary)
	for _, name := range []string{"args", "collect", "get", "map", "as_str", "unwrap_or"} {
		e2eRequireStdNode(t, result, basetypes.KindFunction, name)
	}
	e2eRequireInlineConst(t, result, "\"whoami\"")
	e2eRequireEdgeToName(t, result, basetypes.EdgeValueFlow, "", basetypes.KindLocal, "cmd")
}

func e2eRequireNode(t *testing.T, result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) *basetypes.Node {
	t.Helper()
	if node := findNode(result, kind, name); node != nil {
		return node
	}
	t.Fatalf("missing %s node %q", kind, name)
	return nil
}

func e2eRequireStdNode(t *testing.T, result *basetypes.ExtractionResult, kind basetypes.NodeKind, name string) {
	t.Helper()
	node := e2eRequireNode(t, result, kind, name)
	if node.ModuleClass != basetypes.ModuleStandardLibrary {
		t.Fatalf("module classification mismatch: want %d, got %d", basetypes.ModuleStandardLibrary, node.ModuleClass)
	}
	e2eRequireMeta(t, node.Meta, basetypes.MetaBuiltin, true)
}

func e2eRequireInlineConst(t *testing.T, result *basetypes.ExtractionResult, value string) {
	t.Helper()
	node := e2eRequireNode(t, result, basetypes.KindConstant, value)
	if node.DeclarationOrigin != basetypes.DeclarationInline {
		t.Fatalf("inline declaration origin mismatch: %#v", node)
	}
	e2eRequireMeta(t, node.Meta, basetypes.MetaValue, value)
}

func e2eRequireImportSource(t *testing.T, result *basetypes.ExtractionResult, name string, moduleClass basetypes.ModuleClass) {
	t.Helper()
	node := e2eRequireNode(t, result, basetypes.KindImport, name)
	if node.ModuleClass != moduleClass {
		t.Fatalf("module classification mismatch: want %d, got %d", moduleClass, node.ModuleClass)
	}
	if _, ok := node.Meta[basetypes.MetaSource]; ok {
		t.Fatal("ordinary import node must not mirror source in MetaSource")
	}
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != basetypes.EdgeImports || edge.TargetModuleClass != moduleClass {
			continue
		}
		tn := basetypes.ParseToNode(edge.To)
		if e2eImportEndpointMatches(tn, name) {
			return
		}
	}
	t.Fatalf("missing import edge module class %d for %q", moduleClass, name)
}

func e2eImportEndpointMatches(tn basetypes.ToNode, name string) bool {
	if tn.Name == name || tn.PkgName == name || strings.Contains(tn.PkgName, name) {
		return true
	}
	normalizedName := strings.ReplaceAll(strings.TrimPrefix(name, "."), ".", "/")
	normalizedPkg := strings.ReplaceAll(tn.PkgName, "\\", "/")
	return normalizedName != "" && strings.Contains(normalizedPkg, normalizedName)
}

func e2eRequireEdgeToName(t *testing.T, result *basetypes.ExtractionResult, kind basetypes.EdgeKind, fromID string, toKind basetypes.NodeKind, toName string) {
	t.Helper()
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != kind {
			continue
		}
		if fromID != "" && edge.From != fromID {
			continue
		}
		tn := basetypes.ParseToNode(edge.To)
		if tn.NodeKind == toKind && tn.Name == toName {
			return
		}
	}
	t.Fatalf("missing %s edge to %s %q", kind, toKind, toName)
}

func e2eRequireResolverEdgeTo(t *testing.T, result *basetypes.ExtractionResult, kind basetypes.EdgeKind, toKind basetypes.NodeKind, toName string) {
	t.Helper()
	for _, edge := range result.Edges {
		if edge == nil || edge.Kind != kind {
			continue
		}
		tn := basetypes.ParseToNode(edge.To)
		if tn.NodeKind != toKind || tn.Name != toName {
			continue
		}
		reason, ok := edge.Meta[basetypes.MetaResolverReason].(string)
		if !ok || (reason != basetypes.ResolverReasonCrossFileOrDynamic && reason != basetypes.ResolverReasonUnresolvedTarget) {
			t.Fatalf("meta resolver_reason mismatch: want a known resolver reason, got %v", edge.Meta[basetypes.MetaResolverReason])
		}
		return
	}
	t.Fatalf("missing resolver-owned %s edge to %s %q", kind, toKind, toName)
}

func e2eRequireMeta(t *testing.T, meta map[string]any, key string, want any) {
	t.Helper()
	if meta == nil {
		t.Fatalf("missing meta, want %s=%v", key, want)
	}
	if got := meta[key]; got != want {
		t.Fatalf("meta %s mismatch: want %v, got %v", key, want, got)
	}
}
