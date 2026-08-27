package tsmgr

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

// TestRegisterAll_Count guards against silent regressions in the current
// registry snapshot. Update the lower bound only when RegisterAll gains
// or loses language registrations intentionally.
func TestRegisterAll_Count(t *testing.T) {
	reg := NewRegistry()
	require.NoError(t, reg.RegisterAll())

	langs := reg.SupportedLanguages()
	want := append([]string(nil), basetypes.BuiltInLanguageNames...)
	sort.Strings(want)
	assert.Equal(t, want, langs,
		"language registry changed without updating the supported-language contract")
}
