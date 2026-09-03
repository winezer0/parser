package detect

import (
	"embed"
	"fmt"

	"github.com/winezer0/parser/langmeta/internal/metaconfig"
)

//go:embed data.yaml
var dataFiles embed.FS

type yamlDetectLanguageData struct {
	Extensions       []string `yaml:"extensions,omitempty"`
	FileNames        []string `yaml:"file_names,omitempty"`
	Interpreters     []string `yaml:"interpreters,omitempty"`
	Aliases          []string `yaml:"aliases,omitempty"`
	SharedExtensions []string `yaml:"shared_extensions,omitempty"`
}

type yamlDetectData struct {
	SchemaVersion int                               `yaml:"schema_version"`
	Languages     map[string]yamlDetectLanguageData `yaml:"languages"`
}

var (
	extToLang           = map[string]string{}
	exactFileNames      = map[string]string{}
	shebangInterpreters = map[string]string{}
	languageAliases     = map[string]string{}
	sharedExtensions    = map[string][]string{}
)

func init() {
	var data yamlDetectData
	if err := metaconfig.LoadFile(dataFiles, "data.yaml", &data); err != nil {
		panic(err)
	}
	if err := metaconfig.ValidateSchema(data.SchemaVersion); err != nil {
		panic(err)
	}
	for language, languageData := range data.Languages {
		if language == "" {
			panic("empty detection language")
		}
		for _, extension := range languageData.Extensions {
			if extension == "" {
				panic(fmt.Errorf("%s: empty extension", language))
			}
			if previous, exists := extToLang[extension]; exists && previous != language {
				panic(fmt.Errorf("extension %q is assigned to both %q and %q", extension, previous, language))
			}
			extToLang[extension] = language
		}
		for _, fileName := range languageData.FileNames {
			if fileName == "" {
				panic(fmt.Errorf("%s: empty file name", language))
			}
			if previous, exists := exactFileNames[fileName]; exists && previous != language {
				panic(fmt.Errorf("file name %q is assigned to both %q and %q", fileName, previous, language))
			}
			exactFileNames[fileName] = language
		}
		for _, interpreter := range languageData.Interpreters {
			if interpreter == "" {
				panic(fmt.Errorf("%s: empty interpreter", language))
			}
			shebangInterpreters[interpreter] = language
		}
		for _, alias := range languageData.Aliases {
			if alias == "" {
				panic(fmt.Errorf("%s: empty language alias", language))
			}
			languageAliases[alias] = language
		}
		if len(languageData.SharedExtensions) > 0 {
			sharedExtensions[language] = append([]string(nil), languageData.SharedExtensions...)
		}
	}
}
