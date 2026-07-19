package csharp

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestCSharpLocalVariableEmitted 验证局部变量声明生成 KindVariable 节点
func TestCSharpLocalVariableEmitted(t *testing.T) {
	src := []byte(`class App {
    void Run() {
        var cmd = "ls";
        string mode = "fast";
    }
}
`)
	extractor := NewCSharpExtractor()
	result, err := extractor.Extract("Test.cs", src, nil)
	if err != nil {
		t.Fatal(err)
	}

	var foundVar bool
	for _, n := range result.Nodes {
		if n.Kind == basetypes.KindVariable && n.Name == "cmd" {
			foundVar = true
			// 验证 ID 格式正确
			parsed := basetypes.ParseUnifiedNodeID(n.ID)
			if parsed.NodeKind != basetypes.KindVariable {
				t.Errorf("expected KindVariable, got %s", parsed.NodeKind)
			}
			break
		}
	}
	if !foundVar {
		t.Error("expected KindVariable node for 'cmd' local variable")
	}
}
