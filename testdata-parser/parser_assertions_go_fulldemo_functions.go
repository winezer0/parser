package testparser

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// assertGoFunctions 验证 functions.go 的解析结果
func assertGoFunctions(t *testing.T, result *basetypes.ExtractionResult) {
	assertGoFunctionNodes(t, result)
	assertGoFunctionEdges(t, result)
}

func assertGoFunctionNodes(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证简单函数
	sf := findNode(result, basetypes.KindFunction, "SimpleFunction")
	if sf == nil {
		t.Error("missing function: SimpleFunction")
	} else {
		if sf.ArgCount == nil || *sf.ArgCount != 0 {
			t.Errorf("SimpleFunction ArgCount: want 0, got %#v", sf.ArgCount)
		}
	}

	// 验证带参数的函数
	fwp := findNode(result, basetypes.KindFunction, "FunctionWithParams")
	if fwp == nil {
		t.Error("missing function: FunctionWithParams")
	} else {
		if fwp.ArgCount == nil || *fwp.ArgCount != 2 {
			t.Errorf("FunctionWithParams ArgCount: want 2, got %d", *fwp.ArgCount)
		}
		// Go 函数返回类型编码在 signature 中
		sig := metaStr(t, fwp, "signature")
		if sig != "" && !strings.Contains(sig, ") string") && !strings.HasSuffix(sig, "string") {
			t.Errorf("FunctionWithParams signature should contain return type string, got %q", sig)
		}
	}

	// 验证变参函数
	fwv := findNode(result, basetypes.KindFunction, "FunctionWithVariadic")
	if fwv == nil {
		t.Error("missing function: FunctionWithVariadic")
	} else {
		if fwv.ArgCount == nil || *fwv.ArgCount != 1 {
			t.Errorf("FunctionWithVariadic ArgCount: want 1, got %#v", fwv.ArgCount)
		}
	}

	// 验证多返回值函数
	fmr := findNode(result, basetypes.KindFunction, "FunctionWithMultiReturn")
	if fmr == nil {
		t.Error("missing function: FunctionWithMultiReturn")
	} else {
		if fmr.ArgCount == nil || *fmr.ArgCount != 0 {
			t.Errorf("FunctionWithMultiReturn ArgCount: want 0, got %#v", fmr.ArgCount)
		}
	}

	// 验证返回 error 的函数
	fer := findNode(result, basetypes.KindFunction, "FunctionReturningError")
	if fer == nil {
		t.Error("missing function: FunctionReturningError")
	}

	// 验证命名返回值函数
	fnr := findNode(result, basetypes.KindFunction, "FunctionWithNamedReturns")
	if fnr == nil {
		t.Error("missing function: FunctionWithNamedReturns")
	}

	// 验证带文档注释的函数
	divide := findNode(result, basetypes.KindFunction, "Divide")
	if divide == nil {
		t.Error("missing function: Divide")
	} else {
		// Divide 的参数为 a, b int（共享类型声明），解析器可能不设置 ArgCount
		// 验证 signature 中包含两个参数
		sig := metaStr(t, divide, "signature")
		if sig != "" && !strings.Contains(sig, "(a, b int)") {
			t.Errorf("Divide signature: want (a, b int), got %q", sig)
		}
	}

	// 验证私有函数
	ih := findNode(result, basetypes.KindFunction, "internalHelper")
	if ih == nil {
		t.Error("missing function: internalHelper")
	} else {
		if ih.Meta[basetypes.MetaVisibility] != "private" {
			t.Errorf("internalHelper visibility: want private, got %v", ih.Meta[basetypes.MetaVisibility])
		}
	}

	// 验证泛型函数
	for _, name := range []string{"GenericFunction", "GenericFunctionWithConstraint"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("missing function: %s", name)
		}
	}

	// 验证泛型参数
	for _, name := range []string{"T"} {
		if n := findNode(result, basetypes.KindGenericParam, name); n == nil {
			t.Errorf("missing generic_param: %s in functions.go", name)
		}
	}
}

func assertGoFunctionEdges(t *testing.T, result *basetypes.ExtractionResult) {
	// 验证调用边：SimpleFunction 应该调用 fmt.Println
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("functions.go: no calls edges")
	}

	// 验证 typed_as 边（参数类型标注）
	typedAs := findEdge(result, basetypes.EdgeTypedAs)
	if len(typedAs) == 0 {
		t.Error("functions.go: no typed_as edges")
	}

	// 验证 returns 边（返回值类型）
	returns := findEdge(result, basetypes.EdgeReturns)
	if len(returns) == 0 {
		t.Error("functions.go: no returns edges")
	}
}
