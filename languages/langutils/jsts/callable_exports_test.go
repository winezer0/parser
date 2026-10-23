package jsts

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestExportForms keeps callable export stamping separate from lexical occupancy.
func TestExportForms(t *testing.T) {
	for _, tc := range []struct {
		source string
		common bool
		names  []string
	}{
		{"export { local as publicName, other };", false, []string{"local", "other"}},
		{"export { local } from './other';", false, nil},
		{"export default local;", false, nil},
		{"exports.publicName = local", true, []string{"local"}},
		{"module.exports = local", true, []string{"local"}},
		{"module.exports = {local, renamed: other, invalid: factory()}", true, []string{"local", "other"}},
		{"unrelated = factory()", true, nil},
	} {
		t.Run(tc.source, func(t *testing.T) {
			exported := map[string]struct{}{}
			if tc.common {
				collectCommonJSAssignment(tc.source, exported)
			} else {
				collectNamedExports(tc.source, exported)
			}
			var names []string
			for name := range exported {
				names = append(names, name)
			}
			require.ElementsMatch(t, tc.names, names)
		})
	}
	for _, value := range []string{"local", "$value1", "_value"} {
		require.True(t, isJSImportIdentifier(value))
	}
	for _, value := range []string{"", "1value", "obj.value", "factory()"} {
		require.False(t, isJSImportIdentifier(value))
	}
	StampCallableExports(nil, nil, []*basetypes.Node{nil, {Kind: basetypes.KindVariable}, {Kind: basetypes.KindFunction}}, true)
}
