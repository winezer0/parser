package golang

import (
	"reflect"
	"testing"

	"github.com/winezer0/parser/basetypes"
)

// TestGoCallReceiverConvention uses lexical declarations, including a type name shadowed by a local value.
func TestGoCallReceiverConvention(t *testing.T) {
	const source = "package p\ntype T struct{}\nfunc (r T) M(value string) {}\nfunc run(t T, value string) {\n t.M(value)\n T.M(t, value)\n { T := t; T.M(value) }\n}\n"
	result, err := NewGoExtractor().Extract("receiver.go", []byte(source), nil)
	if err != nil {
		t.Fatal(err)
	}
	var modes []string
	for _, edge := range result.Edges {
		if edge.Kind == basetypes.EdgeCalls {
			mode, _ := edge.Meta[basetypes.MetaCallReceiverMode].(string)
			modes = append(modes, mode)
		}
	}
	want := []string{basetypes.CallReceiverBound, basetypes.CallReceiverExplicit, basetypes.CallReceiverBound}
	if !reflect.DeepEqual(modes, want) {
		t.Fatalf("got %v want %v", modes, want)
	}
	receiver := findGoParamNode(result.Nodes, "r")
	if receiver == nil || receiver.Meta[basetypes.MetaParameterKind] != basetypes.ParameterReceiver || receiver.Meta[basetypes.MetaPosition] != 0 {
		t.Fatalf("receiver declaration missing: %+v", receiver)
	}
}
