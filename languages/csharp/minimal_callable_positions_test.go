package csharp

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpMinimalHandlersReuseConcreteClosures binds route aliases to exact AST callable bodies.
func TestCSharpMinimalHandlersReuseConcreteClosures(t *testing.T) {
	const source = `app.MapGet("/a", () => Run()); app.MapGet("/b", () => Other());
app.MapMethods("/m", new[] { "GET", "POST" }, () =>
{
    return Run();
});
class T { void Setup() { app.MapGet("/nested", () => Run()); } }`
	extractor := NewCSharpExtractor()
	t.Cleanup(func() { require.NoError(t, extractor.Close()) })
	result, err := extractor.Extract("minimal.cs", []byte(source), nil)
	require.NoError(t, err)
	var spans, routes []string
	closures := make(map[string]*basetypes.Node)
	for _, node := range result.Nodes {
		if node.Kind != basetypes.KindClosure {
			continue
		}
		closures[node.ID] = node
		spans = append(spans, fmt.Sprintf("%d:%d-%d:%d", node.StartLine, node.StartCol, node.EndLine, node.EndCol))
		clone := *node
		clone.ID = ""
		require.Equal(t, node.ID, clone.InitNodeID())
	}
	for _, node := range result.Nodes {
		if node.Meta[basetypes.MetaEventKind] != basetypes.EventKindRoute {
			continue
		}
		handlers, ok := node.Meta[basetypes.MetaRouteHandlers].([]string)
		require.True(t, ok)
		require.Len(t, handlers, 1)
		handler := closures[handlers[0]]
		require.NotNil(t, handler, "route must reuse a concrete closure: %v", node.Meta)
		routes = append(routes, fmt.Sprintf("%s %s=%d:%d", node.Meta[basetypes.MetaHTTPMethod], node.Meta[basetypes.MetaPath], handler.StartLine, handler.StartCol))
	}
	sort.Strings(spans)
	sort.Strings(routes)
	require.Equal(t, "1:18-1:29|1:49-1:62|2:47-5:2|6:48-6:59", strings.Join(spans, "|"))
	require.Equal(t, "GET /a=1:18|GET /b=1:49|GET /m=2:47|GET /nested=6:48|POST /m=2:47", strings.Join(routes, "|"))
	var calls []string
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || closures[edge.From] == nil {
			continue
		}
		owner := closures[edge.From]
		target := basetypes.ToNodeFromID(edge.To)
		calls = append(calls, fmt.Sprintf("%d:%d=%s", owner.StartLine, owner.StartCol, target.Name))
	}
	sort.Strings(calls)
	require.Equal(t, "1:18=Run|1:49=Other|2:47=Run|6:48=Run", strings.Join(calls, "|"))
}

// TestCSharpMinimalHandlerSyntaxPreservesPositions covers UTF-8 prefixes and nontrivial lambda forms.
func TestCSharpMinimalHandlerSyntaxPreservesPositions(t *testing.T) {
	for _, test := range []struct {
		name, source, span string
	}{
		{"unicode-prefix", `var label = "中"; app.MapGet("/x", () => Run());`, "1:37-1:48"},
		{"async", `app.MapGet("/x", async () => await Run());`, "1:18-1:41"},
		{"anonymous-method", `app.MapGet("/x", delegate() { return Run(); });`, "1:18-1:46"},
	} {
		t.Run(test.name, func(t *testing.T) {
			extractor := NewCSharpExtractor()
			t.Cleanup(func() { require.NoError(t, extractor.Close()) })
			result, err := extractor.Extract("handler.cs", []byte(test.source), nil)
			require.NoError(t, err)
			var spans, handlers []string
			var closureID string
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindClosure {
					closureID = node.ID
					spans = append(spans, fmt.Sprintf("%d:%d-%d:%d", node.StartLine, node.StartCol, node.EndLine, node.EndCol))
				}
				if node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute {
					handlers = append(handlers, node.Meta[basetypes.MetaRouteHandlers].([]string)...)
				}
			}
			require.Equal(t, test.span, strings.Join(spans, "|"))
			require.Equal(t, []string{closureID}, handlers)
		})
	}
}
