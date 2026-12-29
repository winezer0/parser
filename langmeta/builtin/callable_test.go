package builtin

import (
	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"testing"
)

// TestBuiltinCallableMetadataRetainsContracts checks exact behavior, copied return slots and version bounds.
func TestBuiltinCallableMetadataRetainsContracts(t *testing.T) {
	value, ok := LookupCallable("python", "str.strip", basetypes.KindMethod)
	require.True(t, ok)
	require.Equal(t, []string{"str"}, value.ReturnTypes)
	require.Equal(t, "python.str.strip", value.ContentModel.ID)
	value.ReturnTypes[0] = "mutated"
	again, ok := LookupCallable("python", "str.strip", basetypes.KindMethod)
	require.True(t, ok)
	require.Equal(t, []string{"str"}, again.ReturnTypes)
	prefix, ok := LookupCallable("python", "str.removeprefix", basetypes.KindMethod)
	require.True(t, ok)
	require.Equal(t, "3.9", prefix.Availability.Since)
	_, ok = LookupCallable("python", "str.*", basetypes.KindMethod)
	require.False(t, ok)
	_, ok = LookupCallable("unknown", "str.strip", basetypes.KindMethod)
	require.False(t, ok)
	require.True(t, LookupKind("python", "SyntaxError", basetypes.KindType))
	require.True(t, LookupKind("python", "SyntaxError", basetypes.KindFunction))
	arity, ok := LookupArity("go", "len", basetypes.KindFunction)
	require.True(t, ok)
	require.True(t, arity.IsExact())
	require.Equal(t, 1, arity.Min)
}
