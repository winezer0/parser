package pipeline_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/winezer0/parser/languages/golang"
)

const fullPipelineFunctionCount = 2000

func fullPipelineLargeGoSource() []byte {
	var source strings.Builder
	source.WriteString("package sample\n")
	for index := 0; index < fullPipelineFunctionCount; index++ {
		if index == 0 {
			fmt.Fprintf(&source, "func function%d() int { return %d }\n", index, index)
			continue
		}
		fmt.Fprintf(&source, "func function%d() int { return function%d() + %d }\n", index, index-1, index)
	}
	return []byte(source.String())
}

func BenchmarkFullGoParserLargeFile(b *testing.B) {
	source := fullPipelineLargeGoSource()
	extractor := golang.NewGoExtractor()
	b.ReportAllocs()
	b.ResetTimer()
	for iteration := 0; iteration < b.N; iteration++ {
		result, err := extractor.Extract("large.go", source, nil)
		if err != nil {
			b.Fatal(err)
		}
		if result == nil || result.FileFactIndex == nil || len(result.Nodes) < fullPipelineFunctionCount {
			b.Fatal("full parser extraction returned incomplete facts")
		}
	}
}
