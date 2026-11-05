package rust

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestRustActualResultProjection preserves only directly observed await and successful try payloads.
func TestRustActualResultProjection(t *testing.T) {
	const source = `async fn run() -> Result<(), Error> {
    let pending = source();
    let result = source().await;
    let success = source().await?;
    let sync = source()?;
    let nested = consume(source()).await?;
    Ok(())
}`
	for _, mode := range []struct {
		name    string
		options pipeline.ExtractOptions
	}{{"base", pipeline.DefaultExtractOptions()}, {"full", pipeline.FullValueFlowOptions()}} {
		t.Run(mode.name, func(t *testing.T) {
			result, err := NewRustExtractorWithOptions(mode.options).Extract("projection.rs", []byte(source), nil)
			require.NoError(t, err)
			got := map[string][2]bool{}
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeReturnsTo || edge.Meta[basetypes.MetaReturnsToCall] != true || basetypes.ToNodeFromID(edge.To).NodeKind != basetypes.KindLocal {
					continue
				}
				got[basetypes.ToNodeFromID(edge.To).Name] = [2]bool{edge.Meta[basetypes.MetaCallResultAwaited] == true, edge.Meta[basetypes.MetaCallResultSucceeded] == true}
			}
			require.Equal(t, map[string][2]bool{"pending": {false, false}, "result": {true, false}, "success": {true, true}, "sync": {false, true}, "nested": {true, true}}, got)
		})
	}
}
