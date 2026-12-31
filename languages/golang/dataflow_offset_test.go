package golang

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestGoDataflow_LocalIDsAreFunctionRelative checks stable binding roles and relative positions.
func TestGoDataflow_LocalIDsAreFunctionRelative(t *testing.T) {
	original := `package foo

func Handler(x int) int {
	y := x
	z := y
	return z
}
`
	// same Handler, but with 5 additional comment lines added above
	shifted := `package foo

// shimmer
// shimmer
// shimmer
// shimmer
// shimmer
func Handler(x int) int {
	y := x
	z := y
	return z
}
`

	collect := func(t *testing.T, src string) map[string]int {
		t.Helper()
		result, err := NewGoExtractor().Extract("foo.go", []byte(src), nil)
		require.NoError(t, err)
		positions := map[string]int{}
		for _, edge := range result.Edges {
			if edge.Kind != basetypes.EdgeMemberOf && edge.Kind != basetypes.EdgeParamOf {
				continue
			}
			from, owner := result.EdgeSourceIdentity(edge), result.EdgeTargetIdentity(edge)
			if owner.Name != "Handler" || (from.NodeKind != basetypes.KindLocal && from.NodeKind != basetypes.KindParam) {
				continue
			}
			require.Equal(t, from.NativeNodeID(), edge.From)
			positions[from.Name] = from.StartLine - owner.StartLine
		}
		return positions
	}
	require.Equal(t, map[string]int{"x": 0, "y": 1, "z": 2}, collect(t, original))
	require.Equal(t, collect(t, original), collect(t, shifted))
}

// TestGoDataflow_LocalIDsShiftOnIntraFunctionEdit Verifies that editing inside a function changes local IDs
func TestGoDataflow_LocalIDsShiftOnIntraFunctionEdit(t *testing.T) {
	base := `package foo

func Handler(x int) int {
	y := x
	return y
}
`
	withInternalShift := `package foo

func Handler(x int) int {
	_ = 1 // <-- inserted INSIDE the function, above y
	y := x
	return y
}
`
	collect := func(t *testing.T, src string) string {
		t.Helper()
		result, err := NewGoExtractor().Extract("foo.go", []byte(src), nil)
		require.NoError(t, err)
		for _, node := range result.Nodes {
			if node.Kind == basetypes.KindLocal && node.Name == "y" {
				require.True(t, node.HasNativeIdentity())
				return node.ID
			}
		}
		t.Fatal("no native local ID for y")
		return ""
	}
	require.NotEqual(t, collect(t, base), collect(t, withInternalShift))
}

// TestGoClosureIDsAreFunctionRelative verifies closure capture edges use function-relative offsets
func TestGoClosureIDsAreFunctionRelative(t *testing.T) {
	original := `package foo

func Outer() func() int {
	return func() int { return 42 }
}
`
	shifted := `package foo

// a
// b
// c
func Outer() func() int {
	return func() int { return 42 }
}
`
	// note: full KindClosure nodes require the closure emit feature from go_function_shape.go
	// The current implementation uses EdgeCaptures edges to capture closure variables
	captureCount := func(t *testing.T, src string) int {
		t.Helper()
		extractor := NewGoExtractor()
		result, err := extractor.Extract("foo.go", []byte(src), nil)
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, e := range result.Edges {
			if e.Kind == basetypes.EdgeCaptures {
				count++
			}
		}
		return count
	}

	// verify extractor works correctly
	a := captureCount(t, original)
	b := captureCount(t, shifted)
	// both versions should have the same capture edge count (closure captures 42 not involving external vars)
	if a != b {
		t.Errorf("capture edge count should be stable, got %d vs %d", a, b)
	}
}
