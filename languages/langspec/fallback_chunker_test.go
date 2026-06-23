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

const pl1Source = `/* a tiny PL/I-ish program */
MAIN: PROC OPTIONS(MAIN);
  PUT LIST('hi');
END MAIN;

HELPER: PROC;
  RETURN;
END HELPER;
`

func pl1Spec() config.FallbackChunkerSpec {
	return config.FallbackChunkerSpec{
		Language:   "pl1",
		Extensions: []string{".pl1"},
		Patterns: []config.ChunkPattern{
			{Kind: "function", Regex: `(?m)^\s*([A-Z][A-Z0-9_]*):\s+PROC`, NameGroup: 1},
		},
	}
}

func TestRegisterFallbackChunkersRegistersAndExtracts(t *testing.T) {
	reg := tsmgr.NewRegistry()
	RegisterFallbackChunkers(reg, []config.FallbackChunkerSpec{pl1Spec()}, nil)
	ext, ok := reg.GetByLanguage("pl1")
	require.True(t, ok)
	assert.Equal(t, "pl1", ext.Language())
	assert.Equal(t, []string{".pl1"}, ext.Extensions())
	res, err := ext.Extract("prog.pl1", []byte(pl1Source))
	require.NoError(t, err)
	require.NotNil(t, res)
	require.Len(t, res.Nodes, 3)
	assert.Equal(t, basetypes.KindFile, res.Nodes[0].Kind)
	assert.Equal(t, basetypes.NodeString("prog.pl1"), res.Nodes[0].ID)
	main := res.Nodes[1]
	assert.Equal(t, basetypes.NodeString("NODE::[function]::[MAIN]::[prog.pl1]::[2]::[0]"), main.ID)
	assert.Equal(t, basetypes.KindFunction, main.Kind)
	assert.Equal(t, "MAIN", main.Name)
	assert.Equal(t, 2, main.StartLine)
	helper := res.Nodes[2]
	assert.Equal(t, basetypes.NodeString("NODE::[function]::[HELPER]::[prog.pl1]::[6]::[0]"), helper.ID)
	assert.Equal(t, "HELPER", helper.Name)
	assert.Equal(t, 6, helper.StartLine)
	require.Len(t, res.Edges, 2)
	for _, e := range res.Edges {
		assert.Equal(t, basetypes.NodeString("prog.pl1"), e.From)
		assert.Equal(t, basetypes.EdgeDefines, e.Kind)
	}
	assert.Equal(t, basetypes.NodeString("NODE::[function]::[MAIN]::[prog.pl1]::[2]::[0]"), res.Edges[0].To)
	assert.Equal(t, basetypes.NodeString("NODE::[function]::[HELPER]::[prog.pl1]::[6]::[0]"), res.Edges[1].To)
}

func TestRegexChunkerDefaultsNameGroupToOne(t *testing.T) {
	spec := pl1Spec()
	spec.Patterns[0].NameGroup = 0
	reg := tsmgr.NewRegistry()
	RegisterFallbackChunkers(reg, []config.FallbackChunkerSpec{spec}, nil)
	ext, ok := reg.GetByLanguage("pl1")
	require.True(t, ok)
	res, err := ext.Extract("p.pl1", []byte(pl1Source))
	require.NoError(t, err)
	require.Len(t, res.Nodes, 3)
	assert.Equal(t, "MAIN", res.Nodes[1].Name)
}

func TestRegexChunkerDedupesByID(t *testing.T) {
	spec := config.FallbackChunkerSpec{
		Language:   "pl1",
		Extensions: []string{".pl1"},
		Patterns: []config.ChunkPattern{
			{Kind: "function", Regex: `(?m)^\s*([A-Z][A-Z0-9_]*):\s+PROC`},
			{Kind: "type", Regex: `(?m)^\s*([A-Z][A-Z0-9_]*):\s+PROC`},
		},
	}
	reg := tsmgr.NewRegistry()
	RegisterFallbackChunkers(reg, []config.FallbackChunkerSpec{spec}, nil)
	ext, _ := reg.GetByLanguage("pl1")
	res, err := ext.Extract("d.pl1", []byte(pl1Source))
	require.NoError(t, err)
	require.Len(t, res.Nodes, 3)
}

func TestRegisterFallbackChunkersSkipsInvalidAndCollisions(t *testing.T) {
	reg := tsmgr.NewRegistry()
	reg.Register(golang.NewGoExtractor())
	RegisterFallbackChunkers(reg, []config.FallbackChunkerSpec{
		{Language: "", Extensions: []string{".x"}, Patterns: []config.ChunkPattern{{Kind: "function", Regex: "(x)"}}},
		{Language: "x", Extensions: nil, Patterns: []config.ChunkPattern{{Kind: "function", Regex: "(x)"}}},
		{Language: "x", Extensions: []string{".x"}, Patterns: nil},
		{Language: "go", Extensions: []string{".golang"}, Patterns: []config.ChunkPattern{{Kind: "function", Regex: "(x)"}}},
		{Language: "y", Extensions: []string{".go"}, Patterns: []config.ChunkPattern{{Kind: "function", Regex: "(x)"}}},
		{Language: "bad", Extensions: []string{".b"}, Patterns: []config.ChunkPattern{{Kind: "function", Regex: "([a-z"}}},
		{Language: "onlybadkind", Extensions: []string{".k"}, Patterns: []config.ChunkPattern{{Kind: "nope", Regex: "(x)"}}},
		pl1Spec(),
	}, nil)
	_, hasPL1 := reg.GetByLanguage("pl1")
	assert.True(t, hasPL1)
	for _, lang := range []string{"x", "y", "bad", "onlybadkind"} {
		_, ok := reg.GetByLanguage(lang)
		assert.False(t, ok, lang)
	}
	e, ok := reg.GetByLanguage("go")
	require.True(t, ok)
	assert.Equal(t, "go", e.Language())
}

func TestRegexChunkerDropsInvalidKindKeepsValid(t *testing.T) {
	spec := config.FallbackChunkerSpec{
		Language:   "pl1",
		Extensions: []string{".pl1"},
		Patterns: []config.ChunkPattern{
			{Kind: "not_a_kind", Regex: `(?m)^\s*([A-Z][A-Z0-9_]*):\s+PROC`},
			{Kind: "function", Regex: `(?m)^\s*([A-Z][A-Z0-9_]*):\s+PROC`},
		},
	}
	reg := tsmgr.NewRegistry()
	RegisterFallbackChunkers(reg, []config.FallbackChunkerSpec{spec}, nil)
	ext, ok := reg.GetByLanguage("pl1")
	require.True(t, ok)
	res, err := ext.Extract("k.pl1", []byte(pl1Source))
	require.NoError(t, err)
	require.Len(t, res.Nodes, 3)
	assert.Equal(t, basetypes.KindFunction, res.Nodes[1].Kind)
}
