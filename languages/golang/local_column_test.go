package golang

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoLocalID_HasValidColumn 验证 local 节点 ID 列号不为 -1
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
				// col 0 可能是默认值，对于 let/short-var 应有明确列号
				t.Logf("warn: local %q col=0, might be default", n.Name)
			}
		}
	}
}
