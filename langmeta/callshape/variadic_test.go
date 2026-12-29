package callshape

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonVariadicSignatures selects only alternatives supported by literal argument evidence.
func TestPythonVariadicSignatures(t *testing.T) {
	signatures := []Signature{
		{ArgCount: &basetypes.ArityRange{Min: 1}, ParamTypes: []string{"str | os.PathLike[str]"}, ReturnTypes: []string{"str"}},
		{ArgCount: &basetypes.ArityRange{Min: 1}, ParamTypes: []string{"bytes | os.PathLike[bytes]"}, ReturnTypes: []string{"bytes"}},
	}
	for _, tc := range []struct {
		name    string
		actual  []string
		want    []string
		matched bool
	}{
		{"strings", []string{"builtins.str", "builtins.str"}, []string{"str"}, true},
		{"bytes", []string{"builtins.bytes", "builtins.bytes"}, []string{"bytes"}, true},
		{"mixed", []string{"builtins.str", "builtins.bytes"}, nil, false},
		{"unknown", []string{"", ""}, nil, true},
		{"known prefix", []string{"builtins.bytes", ""}, []string{"bytes"}, true},
		{"custom protocol", []string{"CustomPath"}, nil, true},
		{"invalid literal", []string{"builtins.int"}, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := Select(basetypes.LanguagePython, signatures, Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(len(tc.actual))), ArgumentTypes: tc.actual})
			require.Equal(t, tc.matched, ok)
			require.Equal(t, tc.want, got.ReturnTypes)
		})
	}
	got, ok := Select(basetypes.LanguagePython, signatures, Call{})
	require.True(t, ok)
	require.Nil(t, got.ReturnTypes)
}

// TestVariadicMatchingPreservesUnknownPacking rejects no unsupported language conversion.
func TestVariadicMatchingPreservesUnknownPacking(t *testing.T) {
	for _, language := range []string{basetypes.LanguageJava, basetypes.LanguageGo} {
		_, ok := Select(language, []Signature{{ArgCount: &basetypes.ArityRange{}, ParamTypes: []string{"String[]"}}}, Call{ArgumentTypes: []string{"String", "String"}})
		require.True(t, ok)
	}
	require.Equal(t, basetypes.EvidenceUnknown, Evaluate(basetypes.LanguagePython, []string{"Custom"}, []string{"builtins.str"}))
}
