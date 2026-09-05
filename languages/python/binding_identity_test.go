package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/tsemitter"
)

func TestPythonLocalBindingIdentityIncludesColumn(t *testing.T) {
	em := tsemitter.NewNodeEmitter(tsemitter.NodeEmitterConfig{
		FilePath: "same_line.py",
		Language: basetypes.LanguagePython,
		Result:   &basetypes.ExtractionResult{},
	})
	walker := &pyFlowWalker{filePath: em.FilePath, ownerID: "owner", em: em, emittedLocals: map[string]struct{}{}}
	first := walker.ensureLocalNode("x", 1, 4)
	second := walker.ensureLocalNode("x", 1, 12)
	if first == second {
		t.Fatalf("same-line bindings share ID %q", first)
	}
}
