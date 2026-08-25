package pipeline_test

import (
	"testing"

	"github.com/winezer0/parser/languages/golang"
)

func TestExtractPublishesUnifiedFileFactIndex(t *testing.T) {
	result, err := golang.NewGoExtractor().Extract("sample.go", []byte("package sample\nfunc run() {}\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if result == nil || result.FileFactIndex == nil {
		t.Fatal("extractor did not publish FileFactIndex")
	}
	if result.FileFactIndex.Analysis == nil {
		t.Fatal("FileFactIndex did not publish the structural analysis view")
	}
	if result.FileFactIndex.Analysis != result.FileAnalysisIndex {
		t.Fatal("FileFactIndex and legacy FileAnalysisIndex do not share the same view")
	}
}
