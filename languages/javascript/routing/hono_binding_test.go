package routing_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/languages/javascript"
)

// TestHonoLexicalReceiverFixture rejects unrelated, shadowed and reassigned receivers.
func TestHonoLexicalReceiverFixture(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "vulndemo", "others", "hono-binding", "routes.js"))
	require.NoError(t, err)
	result, err := javascript.NewJavaScriptExtractor().Extract("routes.js", source, nil)
	require.NoError(t, err)
	if result.Tree != nil {
		t.Cleanup(result.Tree.Close)
	}
	paths := map[string]int{}
	for _, node := range result.Nodes {
		if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkHono {
			path, _ := node.Meta[basetypes.MetaPath].(string)
			paths[path]++
		}
	}
	require.Equal(t, map[string]int{"/same": 2, "/alias": 1, "/namespace": 1, "/before": 1}, paths)
}

// TestHonoLexicalBoundaries exercises conservative unsupported and shadowed bindings.
func TestHonoLexicalBoundaries(t *testing.T) {
	for _, test := range []struct {
		name, source string
		want         int
	}{
		{"no import", `const api = new Hono(); api.get('/x', handler);`, 0},
		{"named import", `import { Hono } from 'hono'; const api = new Hono(); api.get('/x', handler);`, 1},
		{"wrong module", `import { Hono } from 'other'; const api = new Hono(); api.get('/x', handler);`, 0},
		{"wrong export", `import { Other } from 'hono'; const api = new Other(); api.get('/x', handler);`, 0},
		{"wrong namespace property", `import * as H from 'hono'; const api = new H.Other(); api.get('/x', handler);`, 0},
		{"missing constructor", `import { Hono } from 'hono'; const api = Hono(); api.get('/x', handler);`, 0},
		{"property receiver", `import { Hono } from 'hono'; const obj = {api: new Hono()}; obj.api.get('/x', handler);`, 0},
		{"destructuring receiver", `import { Hono } from 'hono'; const {api} = obj; api.get('/x', handler);`, 0},
		{"uninitialized receiver", `import { Hono } from 'hono'; let api; api.get('/x', handler);`, 0},
		{"temporal dead zone", `import { Hono } from 'hono'; api.get('/x', handler); const api = new Hono();`, 0},
		{"alias retains instance", `import { Hono } from 'hono'; let api = new Hono(); const alias = api; api = other(); alias.get('/x', handler);`, 1},
		{"alias cycle", `import { Hono } from 'hono'; const a = b; const b = a; a.get('/x', handler);`, 0},
		{"deferred write", `import { Hono } from 'hono'; let api = new Hono(); function mutate(){api = other();} api.get('/x', handler);`, 0},
		{"conflicting import", `import { Hono } from 'hono'; function f(){ const { Hono } = require('other'); const api = new Hono(); api.get('/x', handler); }`, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := javascript.NewJavaScriptExtractor().Extract("routes.js", []byte(test.source), nil)
			require.NoError(t, err)
			if result.Tree != nil {
				t.Cleanup(result.Tree.Close)
			}
			count := 0
			for _, node := range result.Nodes {
				if node.Kind == basetypes.KindEvent && node.Meta[basetypes.MetaEventKind] == basetypes.EventKindRoute && node.Meta[basetypes.MetaFramework] == basetypes.FrameworkHono {
					count++
				}
			}
			require.Equal(t, test.want, count)
		})
	}
}

// BenchmarkHonoLexicalExtraction records whole-extractor work for repeated alias registrations.
func BenchmarkHonoLexicalExtraction(b *testing.B) {
	source := []byte("import { Hono } from 'hono'; const api = new Hono(); const alias = api;\n" + strings.Repeat("alias.get('/x', handler);\n", 100))
	extractor := javascript.NewJavaScriptExtractor()
	b.ReportAllocs()
	b.SetBytes(int64(len(source)))
	for b.Loop() {
		result, err := extractor.Extract("routes.js", source, nil)
		if err != nil {
			b.Fatal(err)
		}
		if result.Tree != nil {
			result.Tree.Close()
		}
	}
}
