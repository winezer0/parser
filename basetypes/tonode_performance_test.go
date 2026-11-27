package basetypes

import "testing"

// BenchmarkCanonicalIdentity measures canonical identity encoding and validation.
func BenchmarkCanonicalIdentity(b *testing.B) {
	target := ToNode{
		IsResolved: true, NodeKind: KindFunction, Name: "Handle",
		FilePath: "controllers/handler.go", StartLine: 42, StartCol: 1,
		QualName: "example.Handle", PkgName: "example", ScopeID: "scope",
		Language: "go",
	}
	id := target.InitToNodeID()
	b.Run("encode", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if got := target.InitToNodeID(); got != id {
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
}
