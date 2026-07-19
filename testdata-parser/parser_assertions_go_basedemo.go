package testparser

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// ===================== Go VulnScenarios 断言 =====================

// assertGoCmdExecInterfaceImpl 验证 cmd_exec/interface_impl.go
func assertGoCmdExecInterfaceImpl(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证类型
	if n := findNode(result, basetypes.KindType, "InterfaceImpl"); n == nil {
		t.Error("go: missing type InterfaceImpl")
	}
	// 验证字段
	if n := findNode(result, basetypes.KindField, "InterfaceImpl.VulnChild"); n == nil {
		t.Error("go: missing field InterfaceImpl.VulnChild")
	}
	// 验证方法
	if n := findNode(result, basetypes.KindMethod, "Run"); n == nil {
		t.Error("go: missing method Run in interface_impl.go")
	} else {
		if metaStr(t, n, basetypes.MetaReceiver) != "InterfaceImpl" {
			t.Errorf("Run receiver: want InterfaceImpl, got %v", n.Meta[basetypes.MetaReceiver])
		}
		if n.ArgCount == nil || *n.ArgCount != 1 {
			t.Errorf("Run ArgCount: want 1, got %#v", n.ArgCount)
		}
	}

	// 验证参数
	params := findNodeKind(result, basetypes.KindParam)
	if len(params) == 0 {
		t.Error("go: interface_impl.go: no param nodes")
	}

	// 验证调用边
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("go: interface_impl.go: no calls edges")
	}

	// 验证 composes 边（结构体嵌入）
	composes := findEdge(result, basetypes.EdgeComposes)
	if len(composes) == 0 {
		t.Error("go: interface_impl.go: no composes edges")
	}
}

// assertGoVulnChild 验证 common/vuln_child.go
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

// assertGoVulnParent 验证 common/vuln_parent.go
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

// assertGoFuncCall 验证 func_call.go
func assertGoFuncCall(t *testing.T, result *basetypes.ExtractionResult) {
	for _, name := range []string{"RunByChild", "RunByInterface"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("go: missing function %s", name)
		}
	}
	if n := findNode(result, basetypes.KindVariable, "runner"); n == nil {
		t.Error("go: missing variable runner in func_call.go")
	}
	// 验证导入
	imports := findNodeKind(result, basetypes.KindImport)
	if len(imports) == 0 {
		t.Error("go: func_call.go: no import nodes")
	}
	// 验证调用边
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("go: func_call.go: no calls edges")
	}
	// 验证实例化边
	instantiates := findEdge(result, basetypes.EdgeInstantiates)
	if len(instantiates) == 0 {
		t.Error("go: func_call.go: no instantiates edges")
	}
	// 验证跨文件调用边使用 UNRS 格式
	assertUNRSFormat(t, result, basetypes.EdgeCalls, 1)
}

// assertGoVulnRunner 验证 iface/vuln_runner.go
func assertGoVulnRunner(t *testing.T, result *basetypes.ExtractionResult) {
	if n := findNode(result, basetypes.KindInterface, "VulnRunner"); n == nil {
		t.Error("go: missing interface VulnRunner")
	} else {
		methods, _ := n.Meta[basetypes.MetaMethods].([]any)
		if len(methods) == 0 {
			t.Error("VulnRunner methods list is empty")
		}
	}
}

// assertGoMain 验证 main.go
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

// assertGoNegativeTest 验证 Go 解析器不提取字符串/注释中的代码
func assertGoNegativeTest(t *testing.T, result *basetypes.ExtractionResult) {
	// 字符串中的 function 不应被提取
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

	// 正向验证：realFunc 应该正常存在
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
