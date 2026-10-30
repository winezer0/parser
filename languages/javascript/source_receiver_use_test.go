package javascript

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// TestReceiverUseOwnership records only class-instance this expressions owned by a method.
func TestReceiverUseOwnership(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   bool
	}{
		{name: "instance method", source: "class C{ m(){ consume(this); } }", want: true},
		{name: "static method", source: "class C{ static m(){ consume(this); } }"},
		{name: "dynamic function receiver", source: "function run(){ consume(this); }"},
		{name: "object method receiver", source: "const value={ m(){ consume(this); } };"},
		{name: "nested function receiver", source: "class C{ m(){ function run(){ consume(this); } } }"},
		{name: "arrow capture deferred", source: "class C{ m(){ const run=()=>consume(this); } }"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			facts, err := NewJavaScriptExtractor().SourceOperationSpans("receiver.js", []byte(test.source))
			if err != nil {
				t.Fatal(err)
			}
			got := make([]string, 0)
			for _, operation := range facts {
				for _, use := range operation.ReceiverUses {
					got = append(got, fmt.Sprintf("%s:%d:%d:%d:%d", use.Type, use.StartByte, use.EndByte, use.StartLine, use.StartCol))
				}
			}
			slices.Sort(got)
			want := []string{}
			if test.want {
				start := strings.Index(test.source, "this")
				if start < 0 {
					t.Fatal("test case has no this expression")
				}
				want = append(want, fmt.Sprintf("this:%d:%d:1:%d", start, start+len("this"), start+1))
			}
			if !slices.Equal(got, want) {
				t.Fatalf("receiver facts=%v want %v", got, want)
			}
		})
	}
}
