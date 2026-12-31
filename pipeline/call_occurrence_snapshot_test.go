package pipeline_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/java"
	"github.com/winezer0/parser/languages/javascript"
	"github.com/winezer0/parser/languages/kotlin"
	"github.com/winezer0/parser/languages/rust"
	"github.com/winezer0/parser/languages/typescript"
	"github.com/winezer0/parser/pipeline"
)

// TestHistoricalSnapshotCallOccurrences independently pins new metadata before historical projection.
func TestHistoricalSnapshotCallOccurrences(t *testing.T) {
	for _, test := range []struct {
		file, source, expression, syntax string
		build                            func() *pipeline.ExtractPipeline
	}{
		{"Main.kt", "fun main() { val value = 1; println(value) }\n", "println(value)", "call_expression", kotlin.NewKotlinExtractor},
		{"main.rs", "fn main() { let value = 1; println!(\"{}\", value); }\n", "println!(\"{}\", value)", "macro_invocation", rust.NewRustExtractor},
	} {
		t.Run(test.file, func(t *testing.T) {
			extractor := test.build()
			t.Cleanup(func() { require.NoError(t, extractor.Close()) })
			result, err := extractor.Extract(test.file, []byte(test.source), nil)
			require.NoError(t, err)
			t.Cleanup(result.Tree.Release)
			var calls []*basetypes.Edge
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls {
					calls = append(calls, edge)
				}
			}
			require.Len(t, calls, 1)
			span, ok := basetypes.CallSourceSpanFromMeta(calls[0].Meta)
			require.True(t, ok)
			start := strings.Index(test.source, test.expression)
			require.Equal(t, basetypes.SyntaxFact{Type: test.syntax, StartByte: uint32(start), EndByte: uint32(start + len(test.expression)), StartLine: 1, EndLine: 1, StartCol: start + 1, EndCol: start + len(test.expression) + 1}, span)
			wire, err := json.Marshal(calls[0])
			require.NoError(t, err)
			var reopened basetypes.Edge
			require.NoError(t, json.Unmarshal(wire, &reopened))
			again, ok := basetypes.CallSourceSpanFromMeta(reopened.Meta)
			require.True(t, ok)
			require.Equal(t, span, again)
		})
	}
}

// TestJavaBindingsReceiveCallOccurrencesAfterAllStages covers argument edges
// whose target is a formal parameter rather than the invoked method itself.
func TestJavaBindingsReceiveCallOccurrencesAfterAllStages(t *testing.T) {
	source := []byte(`class Flow {
    static String invoke_callback(java.util.function.Function<String, String> callback, String value) { return callback.apply(value); }
    static String callback_parameter(String callback_parameterInput) {
        java.util.function.Function<String, String> selected = value -> value;
        String callback_parameterOut = invoke_callback(selected, callback_parameterInput);
        return callback_parameterOut;
    }
}
`)
	extractor := java.NewJavaExtractorWithOptions(pipeline.FullValueFlowOptions())
	t.Cleanup(func() { require.NoError(t, extractor.Close()) })
	result, err := extractor.Extract("Flow.java", source, nil)
	require.NoError(t, err)
	t.Cleanup(result.Tree.Release)

	var call *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && result.EdgeSourceIdentity(edge).Name == "callback_parameter" && result.EdgeTargetIdentity(edge).Name == "invoke_callback" {
			call = edge
		}
	}
	require.NotNil(t, call)
	arguments, returns := 0, 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf && edge.Kind != basetypes.EdgeReturnsTo || edge.Meta[basetypes.MetaCallerCallable] != call.From {
			continue
		}
		siteID, _ := edge.Meta[basetypes.MetaCallSiteID].(string)
		if siteID != call.Meta[basetypes.MetaCallSiteID] || !bindingMatchesCallTarget(result, edge, call) {
			continue
		}
		require.Equal(t, call.Meta[basetypes.MetaOccurrenceID], edge.Meta[basetypes.MetaOccurrenceID])
		if edge.Kind == basetypes.EdgeArgOf {
			arguments++
		} else {
			returns++
		}
	}
	require.Equal(t, 2, arguments, "expected both invocation arguments to align")
	require.GreaterOrEqual(t, returns, 1, "expected its result binding to align")
}

func TestJavaConditionalReceiverBindingsReceiveCallOccurrences(t *testing.T) {
	source := []byte(`class ConditionalFlow {
    static class Box { String value = ""; }
    static String read(Box box) { return box.value; }
    static String caller(String input, boolean flag) {
        Box first = new Box();
        Box second = new Box();
        first.value = input;
        if (flag) { first = second; }
        String output = read(first);
        return output;
    }
}
`)
	extractor := java.NewJavaExtractorWithOptions(pipeline.FullValueFlowOptions())
	t.Cleanup(func() { require.NoError(t, extractor.Close()) })
	result, err := extractor.Extract("ConditionalFlow.java", source, nil)
	require.NoError(t, err)
	t.Cleanup(result.Tree.Release)

	var call *basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && result.EdgeSourceIdentity(edge).Name == "caller" && result.EdgeTargetIdentity(edge).Name == "read" {
			call = edge
		}
	}
	require.NotNil(t, call)

	matched := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf || edge.Meta[basetypes.MetaCallerCallable] != call.From || !bindingMatchesCallTarget(result, edge, call) {
			continue
		}
		if edge.Meta[basetypes.MetaCallSiteID] != call.Meta[basetypes.MetaCallSiteID] {
			continue
		}
		require.Equal(t, call.Meta[basetypes.MetaOccurrenceID], edge.Meta[basetypes.MetaOccurrenceID])
		matched++
	}
	if matched == 0 {
		t.Logf("call: from=%s to=%s line=%d col=%d meta=%v", call.From, call.To, call.Line, call.SourceCol, call.Meta)
		for _, edge := range result.Edges {
			if edge.Kind == basetypes.EdgeArgOf && edge.Meta[basetypes.MetaCallerCallable] == call.From {
				t.Logf("arg: from=%s to=%s line=%d col=%d meta=%v", edge.From, edge.To, edge.Line, edge.SourceCol, edge.Meta)
			}
		}
	}
	require.Greater(t, matched, 0, "expected the receiver argument to keep its exact call occurrence")
}

// TestNestedSameTargetCallFactsKeepExactOccurrences preserves two same-name
// calls that share one start column in a chained TypeScript expression.
func TestNestedSameTargetCallFactsKeepExactOccurrences(t *testing.T) {
	source := []byte(`function twice(chainInput: string) { return axios.get<Payload>(chainInput).then(response => response.data).then(data => { const chainOut = data.value; return chainOut; }); }
`)
	extractor := typescript.NewTypeScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	t.Cleanup(func() { require.NoError(t, extractor.Close()) })
	result, err := extractor.Extract("chain.ts", source, nil)
	require.NoError(t, err)
	t.Cleanup(result.Tree.Release)

	var thenCalls []*basetypes.Edge
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && result.EdgeTargetIdentity(edge).Name == "then" {
			thenCalls = append(thenCalls, edge)
		}
	}
	require.Len(t, thenCalls, 2)
	firstOccurrence, secondOccurrence := thenCalls[0].Meta[basetypes.MetaOccurrenceID], thenCalls[1].Meta[basetypes.MetaOccurrenceID]
	require.NotEqual(t, firstOccurrence, secondOccurrence)

	checked := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf && edge.Kind != basetypes.EdgeReturnsTo || edge.Meta[basetypes.MetaCallerCallable] != thenCalls[0].From {
			continue
		}
		relevant := false
		matchedOccurrence := false
		for _, call := range thenCalls {
			if edge.Meta[basetypes.MetaCallSiteID] == call.Meta[basetypes.MetaCallSiteID] && bindingMatchesCallTarget(result, edge, call) {
				relevant = true
				if edge.Meta[basetypes.MetaOccurrenceID] == call.Meta[basetypes.MetaOccurrenceID] {
					matchedOccurrence = true
				}
			}
		}
		if relevant {
			require.True(t, matchedOccurrence, "binding must point at one exact nested invocation occurrence")
			checked++
		}
	}
	require.GreaterOrEqual(t, checked, 4, "expected both callback arguments and their call results to keep their invocation identity")
}

// TestBindingsReceiveCallOccurrencesAfterAllStages covers language handlers
// that emit binding facts before their corresponding invocation edges.
func TestBindingsReceiveCallOccurrencesAfterAllStages(t *testing.T) {
	source := []byte(`function invoke_callback(callback, value) { return callback(value); }
function callback_parameter(callback_parameterInput) {
    const selected = value => value;
    const callback_parameterOut = invoke_callback(selected, callback_parameterInput);
    return callback_parameterOut;
}
`)
	extractor := javascript.NewJavaScriptExtractorWithOptions(pipeline.FullValueFlowOptions())
	t.Cleanup(func() { require.NoError(t, extractor.Close()) })
	result, err := extractor.Extract("flow.js", source, nil)
	require.NoError(t, err)
	t.Cleanup(result.Tree.Release)

	callsBySite := make(map[string]*basetypes.Edge)
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls {
			continue
		}
		siteID, _ := edge.Meta[basetypes.MetaCallSiteID].(string)
		callsBySite[siteID] = edge
	}
	require.Len(t, callsBySite, 2)

	checked := 0
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeArgOf && edge.Kind != basetypes.EdgeReturnsTo {
			continue
		}
		siteID, _ := edge.Meta[basetypes.MetaCallSiteID].(string)
		call := callsBySite[siteID]
		if call == nil || edge.Meta[basetypes.MetaCallerCallable] != call.From || !bindingMatchesCallTarget(result, edge, call) {
			continue
		}
		require.NotContains(t, edge.Meta[basetypes.MetaOccurrenceID], "occurrence:0", "matching binding was left with a provisional identity")
		require.Equal(t, call.Meta[basetypes.MetaOccurrenceID], edge.Meta[basetypes.MetaOccurrenceID])
		checked++
	}
	require.Equal(t, 5, checked, "expected the callback arg/result and wrapper args/result to align")
}

func bindingMatchesCallTarget(result *basetypes.ExtractionResult, edge, call *basetypes.Edge) bool {
	targets := make([]string, 0, 3)
	if target, _ := edge.Meta[basetypes.MetaCalleeTarget].(string); target != "" {
		targets = append(targets, target)
	}
	if edge.Kind == basetypes.EdgeArgOf && edge.To != "" {
		targets = append(targets, edge.To)
	}
	if edge.Kind == basetypes.EdgeReturnsTo && edge.From != "" {
		targets = append(targets, edge.From)
	}
	callTarget := result.EdgeTargetIdentity(call)
	for _, target := range targets {
		identity := result.EndpointIdentity(target)
		if target == call.To || identity.MatchesResolvedCallTarget(callTarget) ||
			callTarget.MatchesResolvedCallTarget(identity) || sameUnresolvedTargetIdentity(identity, callTarget) {
			return true
		}
	}
	return false
}

func sameUnresolvedTargetIdentity(left, right basetypes.ToNode) bool {
	if left.ID == "" || right.ID == "" || left.IsResolved || right.IsResolved {
		return false
	}
	if left.NodeKind == "" || !sameInvocationCallableKind(left.NodeKind, right.NodeKind) || left.SymbolName() == "" || left.SymbolName() != right.SymbolName() {
		return false
	}
	for _, fields := range [][2]string{{left.PkgName, right.PkgName}, {left.Language, right.Language}, {left.TypeName, right.TypeName}, {left.ScopeID, right.ScopeID}} {
		if fields[0] != "" && fields[1] != "" && fields[0] != fields[1] {
			return false
		}
	}
	return true
}

func sameInvocationCallableKind(left, right basetypes.NodeKind) bool {
	if left == right {
		return true
	}
	return left == basetypes.KindFunction && right == basetypes.KindMethod || left == basetypes.KindMethod && right == basetypes.KindFunction
}
