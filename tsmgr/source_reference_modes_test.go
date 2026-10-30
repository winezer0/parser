package tsmgr

import (
	"github.com/winezer0/parser/basetypes"
	"testing"
)

// TestArgumentReferenceModes retains permissions without silently treating reference syntax as copied values.
func TestArgumentReferenceModes(t *testing.T) {
	for _, test := range []struct{ name, extension, source, mode string }{
		{"CSharp ref", ".cs", "class C{void F(){Target(ref value);}}", basetypes.ReferenceReadWrite},
		{"CSharp out", ".cs", "class C{void F(){Target(out value);}}", basetypes.ReferenceWriteOnly},
		{"CSharp in", ".cs", "class C{void F(){Target(in value);}}", basetypes.ReferenceReadOnly},
		{"Rust shared", ".rs", "fn f(){target(&value);}", basetypes.ReferenceReadOnly},
		{"Rust mutable", ".rs", "fn f(){target(&mut value);}", basetypes.ReferenceReadWrite},
		{"C address", ".c", "void f(){target(&value);}", basetypes.ReferencePointer},
		{"C++ address", ".cpp", "void f(){target(&value);}", basetypes.ReferencePointer},
	} {
		t.Run(test.name, func(t *testing.T) {
			found := false
			for _, operation := range sourceBindingFacts(t, test.extension, test.source) {
				for _, call := range operation.Calls {
					for _, argument := range call.Arguments {
						if argument.ReferenceMode == test.mode {
							found = true
						}
					}
				}
			}
			if !found {
				t.Fatalf("reference mode %s missing", test.mode)
			}
		})
	}
}
