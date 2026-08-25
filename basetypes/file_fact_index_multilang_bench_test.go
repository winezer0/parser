package basetypes_test

import (
	"testing"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/prequery"
	tsitter "github.com/winezer0/parser/tsitter"
	"github.com/winezer0/parser/tsitter/golang"
	"github.com/winezer0/parser/tsitter/javascript"
	"github.com/winezer0/parser/tsitter/python"
	"github.com/winezer0/parser/tsitter/typescript"
)

func BenchmarkFileFactIndexByLanguage(b *testing.B) {
	cases := []struct {
		name     string
		source   []byte
		language *tsitter.Language
	}{
		{"Go", []byte("package sample\nfunc run() { value := 1; _ = value }\n"), golang.GetLanguage()},
		{"JavaScript", []byte("function run(value) { return value + 1; }\n"), javascript.GetLanguage()},
		{"TypeScript", []byte("function run(value: number): number { return value + 1; }\n"), typescript.GetLanguage()},
		{"Python", []byte("def run(value):\n    return value + 1\n"), python.GetLanguage()},
	}

	for _, testCase := range cases {
		b.Run(testCase.name+"/Build", func(b *testing.B) {
			tree, err := prequery.ParseFile(testCase.source, testCase.language)
			if err != nil {
				b.Fatal(err)
			}
			defer tree.Close()
			b.ReportAllocs()
			b.ResetTimer()
			for index := 0; index < b.N; index++ {
				facts := basetypes.BuildFileFactIndexWithSourceAndRoot(&basetypes.ExtractionResult{}, testCase.source, tree.RootNode())
				if facts == nil || facts.SyntaxFacts() == nil {
					b.Fatal("missing file facts")
				}
			}
		})

		b.Run(testCase.name+"/StagingAndFinal", func(b *testing.B) {
			tree, err := prequery.ParseFile(testCase.source, testCase.language)
			if err != nil {
				b.Fatal(err)
			}
			defer tree.Close()
			b.ReportAllocs()
			b.ResetTimer()
			for index := 0; index < b.N; index++ {
				result := &basetypes.ExtractionResult{}
				fileBuilder := basetypes.NewFileFactIndexBuilder(result, testCase.source, tree.RootNode())
				fileBuilder.Rebuild(result, testCase.source)
				facts := fileBuilder.Freeze(&basetypes.FlowFactBuilder{}, nil)
				if facts == nil || facts.SyntaxFacts() == nil {
					b.Fatal("missing final file facts")
				}
			}
		})
	}
}
