package langspec

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/config"
	"github.com/winezer0/parser/languages/golang"
	"github.com/winezer0/parser/tsmgr"
)

func TestSubprocessExtractorFailingCommandDegradesToFileNode(t *testing.T) {
	ext := NewSubprocessExtractor(config.ExtractorPluginSpec{
		Language:   "ml",
		Extensions: []string{".ml"},
		Command:    "definitely-not-a-real-command-for-gortex-tests",
	}, nil)
	res, err := ext.Extract("e.ml", []byte("x\ny\n"))
	require.NoError(t, err)
	require.Len(t, res.Nodes, 1)
	assert.Equal(t, basetypes.KindFile, res.Nodes[0].Kind)
	assert.Empty(t, res.Edges)
}

func TestSubprocessExtractorBadJSONDegradesToFileNode(t *testing.T) {
	ext := NewSubprocessExtractor(config.ExtractorPluginSpec{
		Language:   "ml",
		Extensions: []string{".ml"},
		Command:    "go",
		Args:       []string{"env", "GOMOD"},
	}, nil)
	res, err := ext.Extract("b.ml", []byte("x"))
	require.NoError(t, err)
	require.Len(t, res.Nodes, 1)
	assert.Equal(t, basetypes.KindFile, res.Nodes[0].Kind)
}

func TestSubprocessExtractorMissingCommandReturnsFileNode(t *testing.T) {
	ext := NewSubprocessExtractor(config.ExtractorPluginSpec{
		Language:   "ml",
		Extensions: []string{".ml"},
	}, nil)
	res, err := ext.Extract("empty.ml", []byte("x"))
	require.NoError(t, err)
	require.Len(t, res.Nodes, 1)
	assert.Equal(t, basetypes.KindFile, res.Nodes[0].Kind)
	assert.Empty(t, res.Edges)
}

func TestRegisterExtractorPluginsSkipsInvalidAndCollisions(t *testing.T) {
	reg := tsmgr.NewRegistry()
	reg.Register(golang.NewGoExtractor())
	RegisterExtractorPlugins(reg, []config.ExtractorPluginSpec{
		{Language: "", Extensions: []string{".x"}, Command: "cat"},
		{Language: "x", Extensions: nil, Command: "cat"},
		{Language: "x", Extensions: []string{".x"}, Command: ""},
		{Language: "go", Extensions: []string{".golang"}, Command: "cat"},
		{Language: "mygo", Extensions: []string{".go"}, Command: "cat"},
		{Language: "ml", Extensions: []string{".ml"}, Command: "cat"},
	}, nil)
	_, hasML := reg.GetByLanguage("ml")
	assert.True(t, hasML)
	_, hasMygo := reg.GetByLanguage("mygo")
	assert.False(t, hasMygo)
	e, ok := reg.GetByLanguage("go")
	require.True(t, ok)
	assert.Equal(t, "go", e.Language())
}
