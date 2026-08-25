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
	if len(result.FileFactIndex.FunctionNodes) == 0 {
		t.Fatal("FileFactIndex did not publish the structural lookup view")
	}
	if result.FileFactIndex.Syntax == nil || len(result.FileFactIndex.Syntax.All()) == 0 || result.FileFactIndex.Flow == nil {
		t.Fatal("FileFactIndex did not publish syntax and flow facts")
	}
}
