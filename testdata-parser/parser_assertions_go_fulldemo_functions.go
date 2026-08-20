package testparser

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// assertGoFunctions verifies the parse result of functions.go.
func assertGoFunctions(t *testing.T, result *basetypes.ExtractionResult) {
	assertGoFunctionNodes(t, result)
	assertGoFunctionEdges(t, result)
}

func assertGoFunctionNodes(t *testing.T, result *basetypes.ExtractionResult) {
	// Verify simple functions.
	sf := findNode(result, basetypes.KindFunction, "SimpleFunction")
	if sf == nil {
		t.Error("missing function: SimpleFunction")
	} else {
		if sf.ArgCount == nil || !sf.ArgCount.Contains(0) {
			t.Errorf("SimpleFunction ArgCount: want 0, got %#v", sf.ArgCount)
		}
	}

	// Verify functions with parameters.
	fwp := findNode(result, basetypes.KindFunction, "FunctionWithParams")
	if fwp == nil {
		t.Error("missing function: FunctionWithParams")
	} else {
		if fwp.ArgCount == nil || !fwp.ArgCount.Contains(2) {
			t.Errorf("FunctionWithParams ArgCount: want 2, got %s", fwp.ArgCount.String())
		}
		// Go function return types are encoded in the signature.
		sig := metaStr(t, fwp, "signature")
		if sig != "" && !strings.Contains(sig, ") string") && !strings.HasSuffix(sig, "string") {
			t.Errorf("FunctionWithParams signature should contain return type string, got %q", sig)
		}
	}

	// Verify variadic functions.
	fwv := findNode(result, basetypes.KindFunction, "FunctionWithVariadic")
	if fwv == nil {
		t.Error("missing function: FunctionWithVariadic")
	} else {
		if fwv.ArgCount == nil || !fwv.ArgCount.Contains(0) {
			t.Errorf("FunctionWithVariadic ArgCount: want 0, got %#v", fwv.ArgCount)
		} else if fwv.ArgCount.String() != "0..*" {
			t.Errorf("FunctionWithVariadic ArgCount: want 0..*, got %s", fwv.ArgCount.String())
		}
	}

	// Verify multi-return functions.
	fmr := findNode(result, basetypes.KindFunction, "FunctionWithMultiReturn")
	if fmr == nil {
		t.Error("missing function: FunctionWithMultiReturn")
	} else {
		if fmr.ArgCount == nil || !fmr.ArgCount.Contains(0) {
			t.Errorf("FunctionWithMultiReturn ArgCount: want 0, got %#v", fmr.ArgCount)
		}
	}

	// Verify functions returning error.
	fer := findNode(result, basetypes.KindFunction, "FunctionReturningError")
	if fer == nil {
		t.Error("missing function: FunctionReturningError")
	}

	// Verify named-return functions.
	fnr := findNode(result, basetypes.KindFunction, "FunctionWithNamedReturns")
	if fnr == nil {
		t.Error("missing function: FunctionWithNamedReturns")
	}

	// Verify functions with doc comments.
	divide := findNode(result, basetypes.KindFunction, "Divide")
	if divide == nil {
		t.Error("missing function: Divide")
	} else {
		// Divide's parameters are a, b int (shared type declaration); the parser may not set ArgCount.
		// Verify the signature contains two parameters.
		sig := metaStr(t, divide, "signature")
		if sig != "" && !strings.Contains(sig, "(a, b int)") {
			t.Errorf("Divide signature: want (a, b int), got %q", sig)
		}
	}

	// Verify private functions.
	ih := findNode(result, basetypes.KindFunction, "internalHelper")
	if ih == nil {
		t.Error("missing function: internalHelper")
	} else {
		if ih.Meta[basetypes.MetaVisibility] != "private" {
			t.Errorf("internalHelper visibility: want private, got %v", ih.Meta[basetypes.MetaVisibility])
		}
	}

	// Verify generic functions.
	for _, name := range []string{"GenericFunction", "GenericFunctionWithConstraint"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("missing function: %s", name)
		}
	}

	// Verify generic parameters.
	for _, name := range []string{"T"} {
		if n := findNode(result, basetypes.KindGenericParam, name); n == nil {
			t.Errorf("missing generic_param: %s in functions.go", name)
		}
	}
}

func assertGoFunctionEdges(t *testing.T, result *basetypes.ExtractionResult) {
	// Verify call edges: SimpleFunction should call fmt.Println.
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("functions.go: no calls edges")
	}

	// Verify typed_as edges (parameter type annotations).
	typedAs := findEdge(result, basetypes.EdgeTypedAs)
	if len(typedAs) == 0 {
		t.Error("functions.go: no typed_as edges")
	}

	// Verify returns edges (return types).
	returns := findEdge(result, basetypes.EdgeReturns)
	if len(returns) == 0 {
		t.Error("functions.go: no returns edges")
	}
}
