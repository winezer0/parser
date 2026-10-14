package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonDependsEvidenceRequiresFastAPIImport checks imported dependency identity.
func TestPythonDependsEvidenceRequiresFastAPIImport(t *testing.T) {
	cases := []struct {
		name, source string
		want         int
	}{
		{"plain import", "from fastapi import Depends\ndef use():\n    Depends(dep)\n", 1},
		{"alias import", "from fastapi import Depends as D\ndef use():\n    D(dep)\n", 1},
		{"module alias", "import fastapi as fa\ndef use():\n    fa.Depends(dep)\n", 1},
		{"other import", "from fake import Depends\ndef use():\n    Depends(dep)\n", 0},
		{"local name", "def Depends(value):\n    return value\ndef use():\n    Depends(dep)\n", 0},
		{"local shadow", "from fastapi import Depends\ndef use():\n    Depends = factory\n    Depends(dep)\n", 0},
		{"attribute target", "from fastapi import Depends\ndef use():\n    Depends(auth.guard)\n", 1},
		{"keyword dependency", "from fastapi import Depends\ndef use():\n    Depends(dependency=dep)\n", 1},
		{"dynamic dependency", "from fastapi import Depends\ndef use():\n    Depends(factory())\n", 0},
		{"missing dependency", "from fastapi import Depends\ndef use():\n    Depends()\n", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := NewPythonExtractor().Extract("depends.py", []byte(tc.source), nil)
			if err != nil {
				t.Fatal(err)
			}
			found := 0
			for _, edge := range result.Edges {
				if edge.Kind != basetypes.EdgeCalls {
					continue
				}
				for _, via := range edge.Vias {
					if via == basetypes.ViaFastAPIDepends {
						found++
						wantTarget := "dep"
						if tc.name == "attribute target" {
							wantTarget = "guard"
						}
						if basetypes.ToNodeFromID(edge.To).Name != wantTarget {
							t.Errorf("dependency target=%s", edge.To)
						}
					}
				}
			}
			if found != tc.want {
				t.Errorf("depends edges=%d, want %d", found, tc.want)
			}
		})
	}
}
