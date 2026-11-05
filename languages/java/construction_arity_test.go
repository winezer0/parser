package java

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestJavaConstructionArity counts actual syntax arguments independently of available flow sources.
func TestJavaConstructionArity(t *testing.T) {
	const source = `class Flow {
 void run(String value) {
  Factory empty = new Factory();
  Factory direct = new Factory(value);
  Factory nested = new Factory(transform(value));
 }
}`
	result, err := NewJavaExtractorWithOptions(pipeline.FullValueFlowOptions()).Extract("construct.java", []byte(source), nil)
	require.NoError(t, err)
	actual := map[int]int{}
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls && edge.Meta[basetypes.MetaIsConstructor] == true {
			require.NotNil(t, edge.ArgCount)
			require.True(t, edge.ArgCount.IsExact())
			actual[edge.Line] = edge.ArgCount.Min
		}
	}
	require.Equal(t, map[int]int{3: 0, 4: 1, 5: 1}, actual)
}
