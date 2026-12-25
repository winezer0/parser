package golang

import (
	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"testing"
)

// TestGoSpawnTargetEvidence shares authoritative target resolution and occurrence facts with the original call.
func TestGoSpawnTargetEvidence(t *testing.T) {
	const source = `package demo
import pkg "example.invalid/pkg"
type A struct{}
func (*A) Run(v int) {}
func local(v int) {}
func entry(a *A) {
 go local(1); go local(2)
 go a.Run(3)
 go pkg.Run(4)
 go func(v int) { local(v) }(5)
 local(6)
}
`
	result, err := NewGoExtractor().Extract("spawn.go", []byte(source), nil)
	require.NoError(t, err)
	occurrences := map[string]bool{}
	for _, spawn := range result.Edges {
		if spawn.Kind != basetypes.EdgeSpawns {
			continue
		}
		site, _ := spawn.Meta[basetypes.MetaCallSiteID].(string)
		occurrence, _ := spawn.Meta[basetypes.MetaOccurrenceID].(string)
		require.NotEmpty(t, site)
		require.NotEmpty(t, occurrence)
		require.False(t, occurrences[occurrence])
		occurrences[occurrence] = true
		span, ok := basetypes.CallSourceSpanFromMeta(spawn.Meta)
		require.True(t, ok)
		require.Equal(t, spawn.Line, span.StartLine)
		require.Equal(t, spawn.SourceCol, span.StartCol)
		require.Equal(t, basetypes.MetaModeGoroutine, spawn.Meta[basetypes.MetaMode])
		require.Equal(t, basetypes.ReturnUsageGoroutine, spawn.Meta[basetypes.MetaReturnUsage])
		matched := false
		for _, call := range result.Edges {
			if call.Kind != basetypes.EdgeCalls || call.From != spawn.From || call.To != spawn.To || call.Meta[basetypes.MetaOccurrenceID] != occurrence {
				continue
			}
			require.Equal(t, call.Meta[basetypes.MetaCallSiteID], site)
			require.Equal(t, call.SourceFile, spawn.SourceFile)
			require.Equal(t, call.TargetModuleClass, spawn.TargetModuleClass)
			require.Equal(t, call.ResolutionState, spawn.ResolutionState)
			require.Equal(t, call.ResolutionEvidence, spawn.ResolutionEvidence)
			matched = true
		}
		require.True(t, matched, "spawn must reuse its invocation target and full occurrence")
	}
	require.Len(t, occurrences, 5)
}
