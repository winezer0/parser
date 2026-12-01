package basetypes

import (
	"strings"
	"testing"
)

// BenchmarkCanonicalIdentityVariants measures realistic identity shapes independently.
func BenchmarkCanonicalIdentityVariants(b *testing.B) {
	plain := ToNode{IsResolved: true, NodeKind: KindFunction, Name: "Handle", FilePath: "controllers/handler.go",
		StartLine: 42, StartCol: 1, QualName: "example.Handle", PkgName: "example", ScopeID: "scope", Language: "go"}
	long := plain
	long.Name, long.FilePath, long.QualName = strings.Repeat("Handler", 80), strings.Repeat("nested/", 80)+"handler.go", strings.Repeat("pkg.", 80)+"Handle"
	escaped := plain
	escaped.Name, escaped.QualName = "Handle::[nested%value]", "pkg::[nested%value].Handle"
	arity := plain
	maximum := 1000
	arity.ArgCount, arity.PosIndex = &ArityRange{Min: 2, Max: &maximum}, 123
	for _, test := range []struct {
		name   string
		target ToNode
	}{{"plain", plain}, {"long", long}, {"escaped", escaped}, {"arity", arity}} {
		b.Run(test.name, func(b *testing.B) {
			id := test.target.InitToNodeID()
			b.Run("encode", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if got := test.target.InitToNodeID(); got != id {
						b.Fatal(got)
					}
				}
			})
			b.Run("decode", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if got := ToNodeFromID(id); got.ID != id {
						b.Fatal(got)
					}
				}
			})
		})
	}
}
