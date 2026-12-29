package python

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/pipeline"
)

// TestPythonModuleReceiverImports verifies imported paths, aliases and lexical exclusion in native extraction.
func TestPythonModuleReceiverImports(t *testing.T) {
	for _, tc := range []struct{ name, source, module string }{
		{"dotted", "import os.path\ndef run(value):\n    return os.path.join(value)\n", "os.path"},
		{"alias", "import os.path as paths\ndef run(value):\n    return paths.join(value)\n", "os.path"},
		{"root alias", "import os.path as os\ndef run(value):\n    return os.join(value)\n", "os.path"},
		{"root is not submodule", "import os.path\ndef run(value):\n    return os.join(value)\n", "os"},
		{"unimported submodule", "import os\ndef run(value):\n    return os.path.join(value)\n", ""},
		{"unimported alias member", "import os.path as paths\ndef run(value):\n    return paths.extra.join(value)\n", ""},
		{"parameter shadow", "import os.path\ndef run(os, value):\n    return os.path.join(value)\n", ""},
		{"local shadow", "import os.path\ndef run(value):\n    os = value\n    return os.path.join(value)\n", ""},
		{"delayed rebind", "import os.path\ndef run(value):\n    return os.path.join(value)\nos = other\n", ""},
		{"selected earlier", "import os.path\nos.path.join(value)\nimport other as os\n", "os.path"},
		{"selected later", "import os.path\nimport other as os\nos.path.join(value)\n", ""},
		{"dynamic receiver", "import os.path\ndef run(value):\n    return get_os().path.join(value)\n", ""},
	} {
		for mode, options := range map[string]pipeline.ExtractOptions{"default": pipeline.DefaultExtractOptions(), "full": pipeline.FullValueFlowOptions()} {
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				result, err := NewPythonExtractorWithOptions(options).Extract("imports.py", []byte(tc.source), nil)
				require.NoError(t, err)
				var targets []string
				for _, edge := range result.Edges {
					if edge.Kind == basetypes.EdgeCalls && basetypes.ToNodeFromID(edge.To).Name == "join" {
						targets = append(targets, basetypes.ToNodeFromID(edge.To).PkgName)
						if tc.module == "" {
							require.NotContains(t, edge.Meta, basetypes.MetaImportPath)
						} else {
							require.Equal(t, tc.module, edge.Meta[basetypes.MetaImportPath])
						}
					}
				}
				require.Equal(t, []string{tc.module}, targets)
			})
		}
	}
}
