package tsmgr

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestRegisterAll_Count guards against silent regressions in the current
// registry snapshot. Update the lower bound only when RegisterAll gains
// or loses language registrations intentionally.
func TestRegisterAll_Count(t *testing.T) {
	reg := NewRegistry()
	reg.RegisterAll()

	langs := reg.SupportedLanguages()
	assert.GreaterOrEqual(t, len(langs), 11,
		"language count regressed: got %d, want >= 11", len(langs))
	t.Logf("RegisterAll registered %d languages", len(langs))
}
