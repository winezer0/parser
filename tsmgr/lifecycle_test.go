package tsmgr

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
)

type closeTrackingExtractor struct {
	lang       string
	closeCount int
}

func (e *closeTrackingExtractor) Language() string     { return e.lang }
func (e *closeTrackingExtractor) Extensions() []string { return []string{"." + e.lang} }
func (e *closeTrackingExtractor) Extract(string, []byte, *basetypes.ParserContext) (*basetypes.ExtractionResult, error) {
	return &basetypes.ExtractionResult{}, nil
}
func (e *closeTrackingExtractor) Close() error {
	e.closeCount++
	return nil
}

func TestRegistryCloseClosesRegisteredExtractor(t *testing.T) {
	reg := NewRegistry()
	extractor := &closeTrackingExtractor{lang: "tracked"}
	require.NoError(t, reg.Register(extractor))

	require.NoError(t, reg.Close())
	require.Equal(t, 1, extractor.closeCount)
}

func TestRegistryRegisterReleasesReplacedExtractor(t *testing.T) {
	reg := NewRegistry()
	previous := &closeTrackingExtractor{lang: "tracked"}
	replacement := &closeTrackingExtractor{lang: "tracked"}
	require.NoError(t, reg.Register(previous))
	require.NoError(t, reg.Replace(replacement))

	require.Equal(t, 1, previous.closeCount)
	require.Equal(t, 0, replacement.closeCount)
}

func TestRegistryCloseIsIdempotentAndPreventsRegistration(t *testing.T) {
	reg := NewRegistry()
	extractor := &closeTrackingExtractor{lang: "tracked"}
	require.NoError(t, reg.Register(extractor))

	require.NoError(t, reg.Close())
	require.NoError(t, reg.Close())
	require.Equal(t, 1, extractor.closeCount)
	require.Error(t, reg.Register(&closeTrackingExtractor{lang: "later"}))
	_, ok := reg.GetByLanguage("tracked")
	require.False(t, ok)
}
