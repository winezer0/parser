package kotlin

import (
	"strings"
	"testing"
)

// BenchmarkKotlinKtorRouteExtraction measures Ktor processing with a reused extractor.
func BenchmarkKotlinKtorRouteExtraction(b *testing.B) {
	source := []byte(`import io.ktor.routing.*

fun Application.module() {
` + strings.Repeat(`    get("/api/users")
`, 128) + `}
`)
	extractor := NewKotlinExtractor()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result, err := extractor.Extract("Application.kt", source, nil)
		if err != nil {
			b.Fatal(err)
		}
		if result == nil || len(result.Nodes) == 0 {
			b.Fatal("extraction returned no nodes")
		}
	}
}
