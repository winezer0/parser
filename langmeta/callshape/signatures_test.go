package callshape

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
)

// TestSelectPreservesSignatureGapsAndSharedFacts gates overload admission and conservative model selection.
func TestSelectPreservesSignatureGapsAndSharedFacts(t *testing.T) {
	one, three := basetypes.ExactArity(1), basetypes.ExactArity(3)
	model := &basetypes.ContentModel{ID: "test", Version: 1}
	signatures := []Signature{{ArgCount: &one, ParamTypes: []string{"String"}, ReturnTypes: []string{"String"}, ContentModel: model, Availability: basetypes.CallableAvailability{Since: "8"}}, {ArgCount: &three, ReturnTypes: []string{"String"}, Availability: basetypes.CallableAvailability{Since: "11"}}}
	for _, tc := range []struct {
		name             string
		count            int
		matched, modeled bool
	}{
		{"one", 1, true, true}, {"gap", 2, false, false}, {"three", 3, true, false}, {"zero", 0, false, false}, {"overflow", 4, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			arity := basetypes.ExactArity(tc.count)
			got, ok := Select(basetypes.LanguageJava, signatures, Call{Arity: &arity})
			require.Equal(t, tc.matched, ok)
			require.Equal(t, tc.modeled, got.ContentModel != nil)
			if ok {
				require.Equal(t, []string{"String"}, got.ReturnTypes)
			}
		})
	}
	got, ok := Select(basetypes.LanguageJava, signatures, Call{})
	require.True(t, ok)
	require.Equal(t, []string{"String"}, got.ReturnTypes)
	require.Nil(t, got.ContentModel)
	require.Nil(t, got.ParamTypes)
	require.Equal(t, basetypes.CallableAvailability{}, got.Availability)
	require.Equal(t, "1..3", got.ArgCount.String())
	got.ReturnTypes[0] = "mutated"
	*got.ArgCount.Max = 99
	require.Equal(t, "String", signatures[0].ReturnTypes[0])
	require.Equal(t, 3, *signatures[1].ArgCount.Max)
	other := []Signature{{ArgCount: &one, ReturnTypes: []string{"String"}}, {ReturnTypes: []string{"int"}}}
	require.Nil(t, Common(other).ArgCount)
	require.Nil(t, Common(other).ReturnTypes)
	require.Nil(t, Common([]Signature{{ArgCount: &one}, {ArgCount: &basetypes.ArityRange{Min: 0}}}).ArgCount.Max)
	require.Equal(t, "1..3", Common([]Signature{{ArgCount: &three}, {ArgCount: &one}}).ArgCount.String())
}

// TestSelectUsesOnlyProvenArgumentContradictions retains unknown conversions and vararg packing.
func TestSelectUsesOnlyProvenArgumentContradictions(t *testing.T) {
	one := basetypes.ExactArity(1)
	for _, tc := range []struct {
		name, language   string
		expected, actual []string
		verdict          basetypes.EvidenceVerdict
	}{
		{"missing", "go", nil, nil, basetypes.EvidenceUnknown},
		{"go count", "go", []string{"int"}, []string{"int", "int"}, basetypes.EvidenceConflict},
		{"java count", "java", []string{"int"}, []string{"int", "int"}, basetypes.EvidenceUnknown},
		{"blank", "go", []string{"int"}, []string{""}, basetypes.EvidenceUnknown},
		{"alias", "go", []string{"byte", "rune", "*T"}, []string{"uint8", "int32", "T"}, basetypes.EvidenceMatch},
		{"interface", "go", []string{"io.Reader"}, []string{"Buffer"}, basetypes.EvidenceUnknown},
		{"any struct pointer", "go", []string{"any"}, []string{"*struct{ Value string }"}, basetypes.EvidenceMatch},
		{"empty interface", "go", []string{"interface {}"}, []string{"string"}, basetypes.EvidenceMatch},
		{"conflict", "go", []string{"int"}, []string{"string"}, basetypes.EvidenceConflict},
		{"exact", "java", []string{"String"}, []string{"String"}, basetypes.EvidenceMatch},
		{"null", "java", []string{"String"}, []string{"null"}, basetypes.EvidenceUnknown},
		{"conversion", "java", []string{"Object"}, []string{"String"}, basetypes.EvidenceUnknown},
		{"array", "java", []string{"Object[]"}, []string{"String"}, basetypes.EvidenceConflict},
		{"generic", "java", []string{"Object[]"}, []string{"T<?>"}, basetypes.EvidenceUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) { require.Equal(t, tc.verdict, Evaluate(tc.language, tc.expected, tc.actual)) })
	}
	_, ok := Select("java", []Signature{{ArgCount: &one, ParamTypes: []string{"String[]"}}}, Call{Arity: &one, ArgumentTypes: []string{"String"}})
	require.False(t, ok)
	_, ok = Select("java", []Signature{{ArgCount: &basetypes.ArityRange{Min: 0}, ParamTypes: []string{"String[]"}}}, Call{Arity: &one, ArgumentTypes: []string{"String"}})
	require.True(t, ok)
	_, ok = Select("java", nil, Call{})
	require.False(t, ok)
}

// TestFromEdgeRestoresActualFacts verifies JSON-shaped metadata and canonical target fallback.
func TestFromEdgeRestoresActualFacts(t *testing.T) {
	require.Equal(t, Call{}, FromEdge(nil))
	one := basetypes.ExactArity(1)
	for _, value := range []any{[]string{"String"}, []any{"String"}} {
		edge := &basetypes.Edge{ArgCount: &one, Meta: map[string]any{basetypes.MetaArgTypes: value}}
		require.Equal(t, Call{Arity: &one, ArgumentTypes: []string{"String"}}, FromEdge(edge))
	}
	target := basetypes.ToNode{NodeKind: basetypes.KindFunction, Name: "f", ArgCount: &one}
	require.Equal(t, &one, FromEdge(&basetypes.Edge{To: target.InitToNodeID()}).Arity)
	target.ID = target.NativeNodeID()
	edge := &basetypes.Edge{}
	edge.SetTarget(target)
	require.Equal(t, &one, FromEdge(edge).Arity)
	require.Equal(t, []string{""}, FromEdge(&basetypes.Edge{Meta: map[string]any{basetypes.MetaArgTypes: []any{1}}}).ArgumentTypes)
}
