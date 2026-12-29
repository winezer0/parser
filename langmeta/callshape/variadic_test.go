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

// TestPackedVariadicArguments distinguishes actual expanded slices from individual elements.
func TestPackedVariadicArguments(t *testing.T) {
	for _, tc := range []struct {
		name, language        string
		parameters, arguments []string
		expanded              bool
		want                  basetypes.EvidenceVerdict
	}{
		{"go elements", "go", []string{"[]string"}, []string{"string", "string"}, false, basetypes.EvidenceMatch},
		{"go invalid element", "go", []string{"[]string"}, []string{"int"}, false, basetypes.EvidenceConflict},
		{"go packed without expansion", "go", []string{"[]string"}, []string{"[]string"}, false, basetypes.EvidenceConflict},
		{"go expanded", "go", []string{"[]string"}, []string{"[]string"}, true, basetypes.EvidenceMatch},
		{"go expanded invalid", "go", []string{"[]string"}, []string{"[]int"}, true, basetypes.EvidenceConflict},
		{"go fixed prefix", "go", []string{"string", "[]string"}, []string{"string", "string", "string"}, false, basetypes.EvidenceMatch},
		{"go missing evidence", "go", []string{"[]string"}, nil, false, basetypes.EvidenceUnknown},
		{"java elements", "java", []string{"String[]"}, []string{"String", "String"}, false, basetypes.EvidenceMatch},
		{"java packed", "java", []string{"String[]"}, []string{"String[]"}, false, basetypes.EvidenceMatch},
		{"java fixed prefix", "java", []string{"String", "String[]"}, []string{"String"}, false, basetypes.EvidenceMatch},
		{"java unknown conversion", "java", []string{"Object[]"}, []string{"Custom"}, false, basetypes.EvidenceUnknown},
		{"unsupported convention", "go", []string{"Unknown"}, []string{"string"}, false, basetypes.EvidenceUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			signature := Signature{ArgCount: &basetypes.ArityRange{Min: len(tc.parameters) - 1}, ParamTypes: tc.parameters}
			require.Equal(t, tc.want, signatureArguments(tc.language, signature, Call{ArgumentTypes: tc.arguments, Expanded: tc.expanded}))
		})
	}
}
