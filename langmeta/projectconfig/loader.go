package projectconfig

import (
	"embed"
	"fmt"
	"sort"

	"github.com/winezer0/parser/langmeta/internal/metaconfig"
)

//go:embed data.yaml
var dataFiles embed.FS

type yamlConfigLanguageData struct {
	Files []string `yaml:"files"`
}

type yamlConfigData struct {
	SchemaVersion int                               `yaml:"schema_version"`
	Languages     map[string]yamlConfigLanguageData `yaml:"languages"`
}

var configFiles []string

func init() {
	seen := map[string]struct{}{}
	var data yamlConfigData
	if err := metaconfig.LoadFile(dataFiles, "data.yaml", &data); err != nil {
		panic(err)
	}
	if err := metaconfig.ValidateSchema(data.SchemaVersion); err != nil {
		panic(err)
	}
	languages := make([]string, 0, len(data.Languages))
	for language := range data.Languages {
		languages = append(languages, language)
	}
	sort.Strings(languages)
	for _, language := range languages {
		for _, fileName := range data.Languages[language].Files {
			if fileName == "" {
				panic(fmt.Errorf("%s: empty project config file name", language))
			}
			if _, exists := seen[fileName]; exists {
				continue
			}
			seen[fileName] = struct{}{}
			configFiles = append(configFiles, fileName)
		}
	}
	sort.Strings(configFiles)
}
