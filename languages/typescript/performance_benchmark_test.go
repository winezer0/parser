package typescript

import (
	"strings"
	"testing"
)

// BenchmarkTypeScriptRouteExtraction measures route processing with a reused extractor.
func BenchmarkTypeScriptRouteExtraction(b *testing.B) {
	source := []byte(`import express from "express";
const app = express();
` + strings.Repeat(`app.get("/users/:id", getUser);
`, 128))
	extractor := NewTypeScriptExtractor()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result, err := extractor.Extract("routes.ts", source, nil)
		if err != nil {
			b.Fatal(err)
		}
		if result == nil || len(result.Nodes) == 0 {
			b.Fatal("extraction returned no nodes")
		}
	}
}
