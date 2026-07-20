package testparser

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// ===================== TypeScript FullDemo 断言 =====================

// assertTSCoverage 验证 tsfulldemo.ts 的解析结果（全功能覆盖）
func assertTSCoverage(t *testing.T, result *basetypes.ExtractionResult) {
	assertTSCoverageTypes(t, result)
	assertTSCoverageFunctions(t, result)
	assertTSCoverageEdges(t, result)
}

func assertTSCoverageTypes(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证接口
	for _, name := range []string{"ILogger", "IConfigProvider", "IExtendedLogger"} {
		if n := findNode(result, basetypes.KindInterface, name); n == nil {
			t.Errorf("missing interface: %s", name)
		}
	}

	// 验证类型别名
	for _, name := range []string{"ID", "Callback", "Result", "UnionType", "Colors", "RGB"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("missing type alias: %s", name)
		}
	}

	// 验证枚举
	for _, name := range []string{"Color", "HttpStatus"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("missing enum type: %s", name)
		}
	}

	// 验证类/类型
	for _, name := range []string{"AppLogger", "AdvancedLogger", "DecoratedService"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("missing type: %s", name)
		}
	}

	// 验证方法
	for _, name := range []string{"constructor", "log", "error", "createDefault", "wrap", "execute"} {
		if n := findNode(result, basetypes.KindMethod, name); n == nil {
			t.Errorf("missing method: %s", name)
		}
	}

	for _, name := range []string{"Date", "Generator<number>", "PropertyDescriptor"} {
		e2eRequireStdNode(t, result, basetypes.KindType, name)
	}
	e2eRequireEdgeToName(t, result, basetypes.EdgeCalls, "", basetypes.KindType, "Date")
}

func assertTSCoverageFunctions(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证函数
	for _, name := range []string{"greet", "configure", "sum", "formatDate", "fetchData",
		"idGenerator", "double", "calculate", "createCounter", "createMultiplier",
		"sealed", "logMethod", "createServices", "runPipeline", "processData",
		"computeValue", "processChain", "getStatus", "buildMessage", "extractConfig",
		"parseInput", "identity", "pair"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("missing function: %s", name)
		}
	}

	// 验证箭头函数形状
	double := findNode(result, basetypes.KindFunction, "double")
	if double != nil && double.Meta != nil {
		if shape, ok := double.Meta[basetypes.MetaFunctionShape].(string); ok && shape != "arrow" {
			t.Errorf("double function_shape: want arrow, got %s", shape)
		}
	}

	// 验证泛型函数
	for _, name := range []string{"identity", "pair"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("missing generic function: %s", name)
		}
	}
	// 验证泛型参数
	for _, name := range []string{"T", "A", "B"} {
		if n := findNode(result, basetypes.KindGenericParam, name); n == nil {
			t.Errorf("missing generic_param: %s", name)
		}
	}

	// 验证闭包
	closures := findNodeKind(result, basetypes.KindClosure)
	if len(closures) == 0 {
		t.Error("tsfulldemo.ts: no closure nodes")
	}

	// 验证局部变量
	locals := findNodeKind(result, basetypes.KindLocal)
	if len(locals) == 0 {
		t.Error("tsfulldemo.ts: no local variable nodes")
	}
}

func assertTSCoverageEdges(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证 imports 边
	imports := findEdge(result, basetypes.EdgeImports)
	if len(imports) == 0 {
		t.Error("tsfulldemo.ts: no imports edges")
	}

	// 验证 calls 边
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("tsfulldemo.ts: no calls edges")
	}

	// 验证 defines 边
	defines := findEdge(result, basetypes.EdgeDefines)
	if len(defines) == 0 {
		t.Error("tsfulldemo.ts: no defines edges")
	}

	// 验证 member_of 边
	memberOf := findEdge(result, basetypes.EdgeMemberOf)
	if len(memberOf) == 0 {
		t.Error("tsfulldemo.ts: no member_of edges")
	}
}
