package testparser

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// ===================== TypeScript FullDemo Assertions =====================

// assertTSCoverage verifies the parse result of tsfulldemo.ts (full feature coverage).
func assertTSCoverage(t *testing.T, result *basetypes.ExtractionResult) {
	assertTSCoverageTypes(t, result)
	assertTSCoverageFunctions(t, result)
	assertTSCoverageEdges(t, result)
}

func assertTSCoverageTypes(t *testing.T, result *basetypes.ExtractionResult) {
	// Verify interfaces.
	for _, name := range []string{"ILogger", "IConfigProvider", "IExtendedLogger"} {
		if n := findNode(result, basetypes.KindInterface, name); n == nil {
			t.Errorf("missing interface: %s", name)
		}
	}

	// Verify type aliases.
	for _, name := range []string{"ID", "Callback", "Result", "UnionType", "Colors", "RGB"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("missing type alias: %s", name)
		}
	}

	// Verify enums.
	for _, name := range []string{"Color", "HttpStatus"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("missing enum type: %s", name)
		}
	}

	// Verify classes/types.
	for _, name := range []string{"AppLogger", "AdvancedLogger", "DecoratedService"} {
		if n := findNode(result, basetypes.KindType, name); n == nil {
			t.Errorf("missing type: %s", name)
		}
	}

	// Verify methods.
	for _, name := range []string{"constructor", "log", "error", "createDefault", "wrap", "execute"} {
		if n := findNode(result, basetypes.KindMethod, name); n == nil {
			t.Errorf("missing method: %s", name)
		}
	}

	for _, name := range []string{"Date", "Generator<number>", "PropertyDescriptor"} {
		e2eRequireBuiltinNode(t, result, basetypes.KindType, name)
	}
	e2eRequireEdgeToName(t, result, basetypes.EdgeCalls, "", basetypes.KindType, "Date")
}

func assertTSCoverageFunctions(t *testing.T, result *basetypes.ExtractionResult) {
	// Verify functions.
	for _, name := range []string{"greet", "configure", "sum", "formatDate", "fetchData",
		"idGenerator", "double", "calculate", "createCounter", "createMultiplier",
		"sealed", "logMethod", "createServices", "runPipeline", "processData",
		"computeValue", "processChain", "getStatus", "buildMessage", "extractConfig",
		"parseInput", "identity", "pair"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("missing function: %s", name)
		}
	}

	// Verify arrow function shapes.
	double := findNode(result, basetypes.KindFunction, "double")
	if double != nil && double.Meta != nil {
		if shape, ok := double.Meta[basetypes.MetaFunctionShape].(string); ok && shape != "arrow" {
			t.Errorf("double function_shape: want arrow, got %s", shape)
		}
	}

	// Verify generic functions.
	for _, name := range []string{"identity", "pair"} {
		if n := findNode(result, basetypes.KindFunction, name); n == nil {
			t.Errorf("missing generic function: %s", name)
		}
	}
	// Verify generic parameters.
	for _, name := range []string{"T", "A", "B"} {
		if n := findNode(result, basetypes.KindGenericParam, name); n == nil {
			t.Errorf("missing generic_param: %s", name)
		}
	}

	// Verify closures.
	closures := findNodeKind(result, basetypes.KindClosure)
	if len(closures) == 0 {
		t.Error("tsfulldemo.ts: no closure nodes")
	}

	// Verify local variables.
	locals := findNodeKind(result, basetypes.KindLocal)
	if len(locals) == 0 {
		t.Error("tsfulldemo.ts: no local variable nodes")
	}
}

func assertTSCoverageEdges(t *testing.T, result *basetypes.ExtractionResult) {
	// Verify imports edges.
	imports := findEdge(result, basetypes.EdgeImports)
	if len(imports) == 0 {
		t.Error("tsfulldemo.ts: no imports edges")
	}

	// Verify calls edges.
	calls := findEdge(result, basetypes.EdgeCalls)
	if len(calls) == 0 {
		t.Error("tsfulldemo.ts: no calls edges")
	}

	// Verify defines edges.
	defines := findEdge(result, basetypes.EdgeDefines)
	if len(defines) == 0 {
		t.Error("tsfulldemo.ts: no defines edges")
	}

	// Verify member_of edges.
	memberOf := findEdge(result, basetypes.EdgeMemberOf)
	if len(memberOf) == 0 {
		t.Error("tsfulldemo.ts: no member_of edges")
	}
}
