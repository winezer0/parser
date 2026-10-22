package builtin

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestAcceptsCall checks catalog arity without inventing constraints for unknown metadata.
func TestAcceptsCall(t *testing.T) {
	for _, tc := range []struct {
		name     string
		language string
		symbol   string
		kind     basetypes.NodeKind
		arity    *basetypes.ArityRange
		want     bool
	}{
		{"zero arguments", basetypes.LanguageKotlin, "run", basetypes.KindFunction, basetypes.ArityPtr(basetypes.ExactArity(0)), false},
		{"one argument", basetypes.LanguageKotlin, "run", basetypes.KindFunction, basetypes.ArityPtr(basetypes.ExactArity(1)), true},
		{"too many arguments", basetypes.LanguageKotlin, "run", basetypes.KindFunction, basetypes.ArityPtr(basetypes.ExactArity(2)), false},
		{"unknown arguments", basetypes.LanguageKotlin, "run", basetypes.KindFunction, nil, true},
		{"unknown metadata", basetypes.LanguageKotlin, "println", basetypes.KindFunction, basetypes.ArityPtr(basetypes.ExactArity(0)), true},
		{"wildcard method", basetypes.LanguageKotlin, "Worker.let", basetypes.KindMethod, basetypes.ArityPtr(basetypes.ExactArity(1)), true},
		{"missing method", basetypes.LanguageKotlin, "Worker.missing", basetypes.KindMethod, nil, false},
		{"wrong kind", basetypes.LanguageKotlin, "run", basetypes.KindType, nil, false},
		{"missing symbol", basetypes.LanguageKotlin, "missing", basetypes.KindFunction, nil, false},
		{"missing language", "", "run", basetypes.KindFunction, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := AcceptsCall(tc.language, tc.symbol, tc.kind, tc.arity); got != tc.want {
				t.Fatalf("AcceptsCall = %t, want %t", got, tc.want)
			}
		})
	}
}

// TestLookupArityReturnsIndependentMetadata prevents callers from mutating the catalog.
func TestLookupArityReturnsIndependentMetadata(t *testing.T) {
	value, ok := LookupArity(basetypes.LanguageKotlin, "run", basetypes.KindFunction)
	if !ok || value == nil || value.String() != "1" {
		t.Fatalf("arity = %v, found = %t", value, ok)
	}
	value.Min = 0
	*value.Max = 9
	value, ok = LookupArity(basetypes.LanguageKotlin, "run", basetypes.KindFunction)
	if !ok || value == nil || value.String() != "1" {
		t.Fatalf("catalog mutated: %v, found = %t", value, ok)
	}
	value, ok = LookupArity(basetypes.LanguageKotlin, "println", basetypes.KindFunction)
	if !ok || value != nil {
		t.Fatalf("unknown arity = %v, found = %t", value, ok)
	}
	value, ok = LookupArity("", "run", basetypes.KindFunction)
	if ok || value != nil {
		t.Fatalf("missing language = %v, found = %t", value, ok)
	}
}
