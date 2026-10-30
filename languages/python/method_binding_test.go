package python

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestPythonMethodDescriptors rejects descriptor rebinding and custom decorator semantics.
func TestPythonMethodDescriptors(t *testing.T) {
	for _, test := range []struct{ name, prefix, decorator, want string }{
		{"instance", "", "", basetypes.CallReceiverBound},
		{"static", "", "    @staticmethod\n", basetypes.CallReceiverNone},
		{"class", "", "    @classmethod\n", basetypes.CallReceiverClass},
		{"custom", "", "    @custom\n", ""},
		{"stacked", "", "    @staticmethod\n    @classmethod\n", ""},
		{"class assignment", "    staticmethod = custom\n", "    @staticmethod\n", ""},
		{"class definition", "    def staticmethod(value): pass\n", "    @staticmethod\n", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := "class Service:\n" + test.prefix + test.decorator + "    def target(receiver, value): pass\n"
			result, err := NewPythonExtractor().Extract("descriptor.py", []byte(source), nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, node := range result.Nodes {
				if node.Kind != basetypes.KindMethod || node.Name != "target" {
					continue
				}
				got, _ := node.Meta[basetypes.MetaReceiverBinding].(string)
				if got != test.want {
					t.Fatalf("binding=%q want=%q", got, test.want)
				}
				return
			}
			t.Fatal("target method missing")
		})
	}
}
