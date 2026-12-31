package java

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaReceiverTypeExpressions retains static factory and field syntax without borrowing an occupied name.
func TestJavaReceiverTypeExpressions(t *testing.T) {
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{
		{"base", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()},
	} {
		t.Run(mode.name, func(t *testing.T) {
			const source = `class Use {
 void known(String cmd) { Runtime.getRuntime().exec(cmd); }
 void fields(Supplier supplier) { supplier.make().box.send(); }
 void shadow(Unknown Runtime, String cmd) { Runtime.getRuntime().exec(cmd); }
}`
			result, err := NewJavaExtractorWithOptions(mode.options).Extract("receiver.java", []byte(source), nil)
			require.NoError(t, err)
			observed := map[int]basetypes.JavaTypeExpression{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls {
					continue
				}
				name := basetypes.ToNodeFromID(edge.To).Name
				if name != "exec" && name != "send" {
					continue
				}
				raw, _ := edge.Meta[basetypes.MetaJavaTypeExpression].(string)
				require.NotEmpty(t, raw)
				var expr basetypes.JavaTypeExpression
				require.NoError(t, json.Unmarshal([]byte(raw), &expr))
				observed[edge.Line] = expr
			}
			require.Equal(t, basetypes.JavaTypeExpression{Method: "getRuntime", Receiver: &basetypes.JavaTypeExpression{RawType: "java.lang.Runtime"}}, observed[2])
			require.Equal(t, "box", observed[3].Field)
			require.Equal(t, "make", observed[3].Receiver.Method)
			require.Equal(t, "Supplier", observed[3].Receiver.Receiver.RawType)
			require.Equal(t, "Unknown", observed[4].Receiver.RawType)
		})
	}
}

// TestJavaStaticReceiverSourceHomonym keeps a declared Runtime type ahead of the implicit catalog.
func TestJavaStaticReceiverSourceHomonym(t *testing.T) {
	const source = `class Runtime {} class Use { void run(String input) { Runtime.getRuntime().exec(input); } }`
	result, err := NewJavaExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("homonym.java", []byte(source), nil)
	require.NoError(t, err)
	found := false
	for _, edge := range result.Edges {
		if edge.Kind != basetypes.EdgeCalls || basetypes.ToNodeFromID(edge.To).Name != "exec" {
			continue
		}
		raw, _ := edge.Meta[basetypes.MetaJavaTypeExpression].(string)
		var expr basetypes.JavaTypeExpression
		require.NoError(t, json.Unmarshal([]byte(raw), &expr))
		require.NotNil(t, expr.Receiver)
		require.Equal(t, "Runtime", expr.Receiver.RawType)
		found = true
	}
	require.True(t, found)
}
