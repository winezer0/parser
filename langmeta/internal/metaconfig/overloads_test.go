package metaconfig

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/callshape"
)

// TestOverloadNormalization validates alternatives through the existing strict callable contract.
func TestOverloadNormalization(t *testing.T) {
	one, three := 1, 3
	valid := SymbolSpec{Package: "example", Receiver: "Builder", Name: "append", Kind: "method", Overloads: []OverloadSpec{
		{Arity: &Arity{Min: 1, Max: &one}, ParamTypes: []string{" String "}, ReturnTypes: []string{"Result"}},
		{Arity: &Arity{Min: 3, Max: &three}, ParamTypes: []string{"String", "int", "int"}, ReturnTypes: []string{"Result"}},
	}}
	got, err := (SymbolCatalog{Symbols: []SymbolSpec{valid}}).Callables("test")
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Len(t, got[0].Signatures, 2)
	require.Equal(t, []string{"String"}, got[0].Signatures[0].ParamTypes)
	require.Equal(t, []string{"Result"}, got[0].ReturnTypes)
	require.Equal(t, "1..3", got[0].Arity.String())
	for _, tc := range []struct {
		name string
		edit func(*SymbolSpec)
	}{
		{"empty", func(s *SymbolSpec) { s.Overloads = []OverloadSpec{} }},
		{"group arity", func(s *SymbolSpec) { s.Arity = &Arity{Min: 0} }},
		{"group result", func(s *SymbolSpec) { s.ReturnTypes = []string{"Result"} }},
		{"missing arity", func(s *SymbolSpec) { s.Overloads[0].Arity = nil }},
		{"invalid arity", func(s *SymbolSpec) { s.Overloads[0].Arity = &Arity{Min: -1} }},
		{"parameter count", func(s *SymbolSpec) { s.Overloads[0].ParamTypes = []string{"String", "int"} }},
		{"empty parameter", func(s *SymbolSpec) { s.Overloads[0].ParamTypes = []string{" "} }},
		{"duplicate", func(s *SymbolSpec) { s.Overloads[1] = s.Overloads[0] }},
		{"duplicate normalized", func(s *SymbolSpec) { s.Overloads[1] = s.Overloads[0]; s.Overloads[1].ParamTypes = []string{"String"} }},
		{"missing identity", func(s *SymbolSpec) { s.Name = "" }},
		{"bad model slot", func(s *SymbolSpec) {
			s.Overloads[0].ContentModel = &basetypes.ContentModel{ID: "bad", Version: 1, CompleteReturns: []int{9}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := valid
			value.Overloads = append([]OverloadSpec(nil), valid.Overloads...)
			tc.edit(&value)
			_, err := (SymbolCatalog{Symbols: []SymbolSpec{value}}).Callables("test")
			require.Error(t, err)
		})
	}
	_, err = (SymbolCatalog{Symbols: []SymbolSpec{valid, valid}}).Callables("test")
	require.ErrorContains(t, err, "duplicated")
	_, err = (SymbolCatalog{Symbols: []SymbolSpec{{Package: "example", Receiver: "Builder", Name: "append", Kind: "method"}, valid}}).Callables("test")
	require.ErrorContains(t, err, "duplicated")
	require.Error(t, ValidateSymbolContract(valid, nil, "builtin"))
	require.Error(t, ValidateSingleSignatureCatalog(got, "external"))
	require.NoError(t, ValidateSingleSignatureCatalog([]CallableSpec{{Name: "single"}}, "external"))
	_, ok := callshape.Select("java", got[0].Signatures, callshape.Call{Arity: basetypes.ArityPtr(basetypes.ExactArity(2))})
	require.False(t, ok)
}

// TestOverloadSchemaRejectsUnknownFields prevents nested identities and misspelled behavior from disappearing.
func TestOverloadSchemaRejectsUnknownFields(t *testing.T) {
	for _, field := range []string{"name: other", "overloads: []", "content_modle: {}"} {
		var catalog SymbolCatalog
		err := DecodeStrict([]byte("symbols:\n- package: example\n  name: f\n  kind: function\n  overloads:\n  - arity: {min: 1, max: 1}\n    "+field+"\n"), "test", &catalog)
		require.Error(t, err)
	}
}
