package rust

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestRustReceiverParameterConvention separates shorthand and typed self from ordinary argument ordinals.
func TestRustReceiverParameterConvention(t *testing.T) {
	for _, test := range []struct {
		name, parameters, mode string
		receiver               bool
	}{
		{"borrowed", "&self, value: i32", basetypes.CallReceiverBound, true},
		{"owned", "self, value: i32", basetypes.CallReceiverBound, true},
		{"typed", "self: Box<Self>, value: i32", basetypes.CallReceiverBound, true},
		{"associated", "value: i32", basetypes.CallReceiverNone, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := NewRustExtractor().Extract("receiver.rs", []byte("struct Service; impl Service { fn target("+test.parameters+") {} }"), nil)
			if err != nil {
				t.Fatal(err)
			}
			seenReceiver, seenValue, seenMethod := false, false, false
			for _, node := range result.Nodes {
				switch {
				case node.Kind == basetypes.KindMethod && node.Name == "target":
					seenMethod = node.Meta[basetypes.MetaReceiverBinding] == test.mode && node.ArgCount != nil && node.ArgCount.IsExact() && node.ArgCount.Min == 1
				case node.Kind == basetypes.KindParam && node.Name == "self":
					seenReceiver = node.Meta[basetypes.MetaPosition] == 0 && node.Meta[basetypes.MetaParameterKind] == basetypes.ParameterReceiver
				case node.Kind == basetypes.KindParam && node.Name == "value":
					seenValue = node.Meta[basetypes.MetaPosition] == 1
				}
			}
			if !seenMethod || !seenValue || seenReceiver != test.receiver {
				t.Fatalf("method=%t value=%t receiver=%t want=%t", seenMethod, seenValue, seenReceiver, test.receiver)
			}
		})
	}
}
