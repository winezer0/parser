package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoLocalID_HasValidColumn verifies that the local node ID column number is not -1
func TestGoLocalID_HasValidColumn(t *testing.T) {
	src := []byte(`package foo

func Handler(cmd string) {
	out := run(cmd)
	_ = out
}
`)
	extractor := NewGoExtractor()
	result, err := extractor.Extract("foo.go", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindLocal {
			parsed := basetypes.ParseUnifiedNodeID(n.ID)
			if parsed.StartCol < 0 {
				t.Errorf("local node %q has column=%d, expected >= 0", n.Name, parsed.StartCol)
			}
			if parsed.StartCol == 0 && n.Name != "" {
				// col 0 may be the default value, there should be an explicit column number for let/short-var
				t.Logf("warn: local %q col=0, might be default", n.Name)
			}
		}
	}
}
