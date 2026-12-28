package java

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestJavaLambdaContextFacts preserves source targets and generic shadowing before cross-file resolution.
func TestJavaLambdaContextFacts(t *testing.T) {
	for _, tc := range []struct {
		name, source, raw, method string
		variables                 []string
		argument                  int
	}{
		{"declaration", `class Use { void inspect() { Convert<String> fn = value -> value.length(); } }`, "Convert<String>", "", nil, 0},
		{"parentheses", `class Use { void inspect() { Convert<String> fn = (value) -> value.length(); } }`, "Convert<String>", "", nil, 0},
		{"cast", `class Use { void inspect() { Object fn = (Convert<String>) (value) -> value.length(); } }`, "Convert<String>", "", nil, 0},
		{"parameter", `class Use { void inspect(Map<Class<?>,Convert<String>> map) { map.put(String.class, value -> value.length()); } }`, "Map<Class<?>,Convert<String>>", "put", nil, 2},
		{"type parameter", `class T {} class Use { <T> void inspect() { Convert<T> fn = value -> value.length(); } }`, "Convert<T>", "", []string{"T"}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewJavaExtractor().Extract("Use.java", []byte(tc.source), nil)
			require.NoError(t, err)
			var contexts []basetypes.JavaLambdaContext
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindClosure {
					continue
				}
				raw, ok := node.Meta[basetypes.MetaJavaLambdaContext].(string)
				require.True(t, ok)
				var context basetypes.JavaLambdaContext
				require.NoError(t, json.Unmarshal([]byte(raw), &context))
				contexts = append(contexts, context)
			}
			require.Len(t, contexts, 1)
			context := contexts[0]
			require.Equal(t, tc.argument, context.Argument)
			require.Equal(t, tc.method, context.Target.Method)
			expression := context.Target
			if tc.method != "" {
				expression = expression.Receiver
			}
			require.Equal(t, tc.raw, expression.RawType)
			require.Equal(t, tc.variables, expression.TypeVariables)
			for _, edge := range result.Edges {
				if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "length" {
					var receiver basetypes.JavaTypeExpression
					raw, ok := edge.Meta[basetypes.MetaJavaTypeExpression].(string)
					require.True(t, ok)
					require.NoError(t, json.Unmarshal([]byte(raw), &receiver))
					require.Equal(t, "value", receiver.Name)
					require.Empty(t, receiver.RawType)
					require.Greater(t, receiver.Declaration.Column, 0)
				}
			}
		})
	}
}

// TestJavaContextSignaturesKeepSourceOrder distinguishes abstract declarations from default/static bodies.
func TestJavaContextSignaturesKeepSourceOrder(t *testing.T) {
	const source = `interface Convert<T,E extends Throwable> { T apply(String value) throws E; default int helper() { return 0; } static int other() { return 0; } }`
	result, err := NewJavaExtractor().Extract("Convert.java", []byte(source), nil)
	require.NoError(t, err)
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindInterface {
			require.Equal(t, []string{"T", "E"}, node.Meta[basetypes.MetaTypeParams])
		}
		if node.Kind == basetypes.KindMethod {
			require.Equal(t, node.Name == "apply", node.Meta[basetypes.MetaIsAbstract])
			if node.Name == "apply" {
				require.Equal(t, []string{"String"}, node.Meta[basetypes.MetaParamTypes])
			}
		}
	}
}
