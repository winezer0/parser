package thirdparty

import (
	"embed"

	"github.com/winezer0/parser/langmeta/internal/catalog"
	"github.com/winezer0/parser/langmeta/internal/matcher"
	"github.com/winezer0/parser/langmeta/internal/metaconfig"
)

//go:embed data_*.yaml
var dataFiles embed.FS

type yamlPackageData struct {
	SchemaVersion             int `yaml:"schema_version"`
	metaconfig.PackageCatalog `yaml:",inline"`
}

func init() {
	err := metaconfig.LoadFS(dataFiles, "data_*.yaml", func(name string, raw []byte) error {
		var data yamlPackageData
		if err := metaconfig.DecodeStrict(raw, name, &data); err != nil {
			return err
		}
		if err := metaconfig.ValidateSchema(data.SchemaVersion); err != nil {
			return err
		}
		language, err := catalog.LanguageFromDataFilename(name)
		if err != nil {
			return err
		}
		rules, err := metaconfig.CompilePackageRules(data.PackageRules, name)
		if err != nil {
			return err
		}
		normalization, err := metaconfig.ParseNormalization(data.Normalization, name)
		if err != nil {
			return err
		}
		packageRules[language] = matcher.RuleSet{Normalization: normalization, Rules: rules}
		return nil
	})
	if err != nil {
		panic(err)
	}
}
