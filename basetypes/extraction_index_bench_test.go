package basetypes

import (
	"strconv"
	"testing"
)

// BenchmarkExtractionResultAddEdge measures indexed edge admission at representative sizes.
func BenchmarkExtractionResultAddEdge(b *testing.B) {
	for _, size := range []int{100, 1000, 10000} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			edges := benchmarkEdges(size)
			b.ReportAllocs()
			b.ResetTimer()
			for iteration := 0; iteration < b.N; iteration++ {
				result := &ExtractionResult{}
				for _, edge := range edges {
					result.AddEdge(edge)
				}
				if len(result.Edges) != size {
					b.Fatalf("edge count = %d, want %d", len(result.Edges), size)
				}
			}
		})
	}
}

func benchmarkEdges(size int) []*Edge {
	edges := make([]*Edge, size)
	for index := range edges {
		edges[index] = &Edge{From: "caller", To: "target-" + strconv.Itoa(index), Kind: EdgeCalls, SourceFile: "benchmark.go", Line: index + 1}
	}
	return edges
}
