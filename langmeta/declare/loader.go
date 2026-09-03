package declare

import (
	"embed"
	"fmt"
	"sort"

	"github.com/winezer0/parser/langmeta/internal/metaconfig"
)

//go:embed data.yaml
var dataFiles embed.FS

type yamlDeclarationLanguageData struct {
	Prefixes        []string `yaml:"prefixes,omitempty"`
	NonDeclKeywords []string `yaml:"non_decl_keywords,omitempty"`
}

type yamlDeclarationData struct {
	SchemaVersion int                                    `yaml:"schema_version"`
	Common        yamlDeclarationLanguageData            `yaml:"common,omitempty"`
	Languages     map[string]yamlDeclarationLanguageData `yaml:"languages,omitempty"`
}

var (
	allDeclPrefixes []string
	nonDeclKeywords []string
)

func init() {
	var data yamlDeclarationData
	if err := metaconfig.LoadFile(dataFiles, "data.yaml", &data); err != nil {
		panic(err)
	}
	if err := metaconfig.ValidateSchema(data.SchemaVersion); err != nil {
		panic(err)
	}
	appendData := func(source yamlDeclarationLanguageData, scope string) {
		for _, prefix := range source.Prefixes {
			if prefix == "" {
				panic(fmt.Errorf("%s: empty declaration prefix", scope))
			}
			allDeclPrefixes = append(allDeclPrefixes, prefix)
		}
		for _, keyword := range source.NonDeclKeywords {
			if keyword == "" {
				panic(fmt.Errorf("%s: empty non-declaration keyword", scope))
			}
			nonDeclKeywords = append(nonDeclKeywords, keyword)
		}
	}
	appendData(data.Common, "common")
	languages := make([]string, 0, len(data.Languages))
	for language := range data.Languages {
		languages = append(languages, language)
	}
	sort.Strings(languages)
	for _, language := range languages {
		appendData(data.Languages[language], language)
	}
}
