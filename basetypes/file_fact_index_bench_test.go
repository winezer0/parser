package basetypes

import (
	"strings"
	"testing"

	"github.com/winezer0/parser/prequery"
	"github.com/winezer0/parser/tsitter/golang"
)

func BenchmarkBuildFileFactIndexWithSyntaxFacts(b *testing.B) {
	var sourceBuilder strings.Builder
	sourceBuilder.WriteString("package sample\n")
	for index := 0; index < 250; index++ {
		sourceBuilder.WriteString("func function")
		sourceBuilder.WriteString(string(rune('A' + index%26)))
		sourceBuilder.WriteString("() { value := 1; _ = value }\n")
	}
	source := []byte(sourceBuilder.String())
	tree, err := prequery.ParseFile(source, golang.GetLanguage())
	if err != nil {
		b.Fatal(err)
	}
	defer tree.Close()

	b.ReportAllocs()
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		facts := BuildFileFactIndexWithSourceAndRoot(&ExtractionResult{}, source, tree.RootNode())
		if facts == nil || facts.SyntaxFacts() == nil {
			b.Fatal("missing file facts")
		}
	}
}
