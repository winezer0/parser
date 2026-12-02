package basetypes

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestDiagnosticIdentityMatchesOriginal preserves exact bytes and the exclusion of explanatory fields.
func TestDiagnosticIdentityMatchesOriginal(t *testing.T) {
	for _, diagnostic := range []StageDiagnostic{
		{}, {Code: GapOpaqueValueFlow, FilePath: "source.php", Symbol: "run", NodeID: "operation", Line: 23, Column: 100},
		{Code: "a\x00b", FilePath: "路径", Symbol: "c:d", Line: -1, Column: 10000},
		{Code: "%s", Message: "detail", Count: 9, Line: int(^uint(0) >> 1), Column: -int(^uint(0)>>1) - 1},
	} {
		expected := fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%d\x00%d", diagnostic.Code, diagnostic.FilePath, diagnostic.Symbol, diagnostic.NodeID, diagnostic.Line, diagnostic.Column)
		require.Equal(t, expected, ValueFlowDiagnosticIdentity(&diagnostic))
		diagnostic.Message, diagnostic.Count = "other detail", 10
		require.Equal(t, expected, ValueFlowDiagnosticIdentity(&diagnostic))
	}
	require.Empty(t, ValueFlowDiagnosticIdentity(nil))
}
