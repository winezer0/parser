// Package catalog provides shared loaders for exact callable metadata.
package catalog

import (
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/winezer0/parser/langmeta/internal/matcher"
	"github.com/winezer0/parser/langmeta/internal/metaconfig"
)

type yamlSymbolData struct {
	SchemaVersion             int `yaml:"schema_version"`
	metaconfig.PackageCatalog `yaml:",inline"`
	metaconfig.SymbolCatalog  `yaml:",inline"`
}

type yamlFallbackData struct {
	SchemaVersion     int                               `yaml:"schema_version"`
	CallableFallbacks []metaconfig.CallableFallbackSpec `yaml:"callable_fallbacks"`
}

// LanguageCatalog contains all metadata decoded from one language YAML file.
type LanguageCatalog struct {
	Headers       []metaconfig.HeaderSpec
	Language      string
	Normalization matcher.Normalization
	PackageRules  []matcher.PackageRule
	Callables     []metaconfig.CallableSpec
	Types         []metaconfig.TypeSpec
	Fields        []metaconfig.FieldSpec
	Globals       []metaconfig.GlobalSpec
}

// CallableGroups partitions normalized callables by their runtime role.
type CallableGroups struct {
	Functions []metaconfig.CallableSpec
	Factories []metaconfig.CallableSpec
	Methods   []metaconfig.CallableSpec
}

// LoadPackageRules loads package classification rules from language YAML files.
func LoadPackageRules(files fs.FS, pattern string) (map[string]matcher.RuleSet, error) {
	catalogs, err := LoadLanguageCatalog(files, pattern)
	if err != nil {
		return nil, err
	}
	result := make(map[string]matcher.RuleSet, len(catalogs))
	for _, languageCatalog := range catalogs {
		result[languageCatalog.Language] = matcher.RuleSet{
			Normalization: languageCatalog.Normalization,
			Rules:         languageCatalog.PackageRules,
		}
	}
	return result, nil
}

// GroupCallables partitions callables using the shared callable vocabulary.
func GroupCallables(specs []metaconfig.CallableSpec) CallableGroups {
	var groups CallableGroups
	for _, spec := range specs {
		switch spec.Kind {
		case metaconfig.CallableFunction:
			groups.Functions = append(groups.Functions, spec)
		case metaconfig.CallableFactory:
			groups.Factories = append(groups.Factories, spec)
		case metaconfig.CallableMethod:
			groups.Methods = append(groups.Methods, spec)
		}
	}
	return groups
}

// LoadLanguageCatalog loads each language YAML file once and returns both its
// package rules and exact callable metadata.
func LoadLanguageCatalog(files fs.FS, pattern string) ([]LanguageCatalog, error) {
	var result []LanguageCatalog
	err := metaconfig.LoadFS(files, pattern, func(name string, raw []byte) error {
		var data yamlSymbolData
		if err := metaconfig.DecodeStrict(raw, name, &data); err != nil {
			return err
		}
		if err := metaconfig.ValidateSchema(data.SchemaVersion); err != nil {
			return err
		}
		language, err := LanguageFromDataFilename(name)
		if err != nil {
			return err
		}
		normalization, err := metaconfig.ParseNormalization(data.Normalization, name)
		if err != nil {
			return err
		}
		rules, err := metaconfig.CompilePackageRules(data.PackageRules, name)
		if err != nil {
			return err
		}
		callables, err := data.SymbolCatalog.Callables(language)
		if err != nil {
			return err
		}
		for index := range callables {
			callables[index].Language = language
		}
		fields, err := data.SymbolCatalog.TypedFields(language)
		if err != nil {
			return err
		}
		globals, err := data.SymbolCatalog.GlobalSymbols(language)
		if err != nil {
			return err
		}
		types, err := data.SymbolCatalog.NamedTypes(language)
		if err != nil {
			return err
		}
		headers, err := data.SymbolCatalog.HeaderBindings(language)
		if err != nil {
			return err
		}
		result = append(result, LanguageCatalog{
			Language: language, Normalization: normalization, PackageRules: rules, Callables: callables, Types: types, Fields: fields, Globals: globals, Headers: headers,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// LoadCallableFallbackSpecs loads low-confidence callable policy from fallback_<language>.yaml files.
func LoadCallableFallbackSpecs(files fs.FS, pattern string) ([]metaconfig.CallableFallbackSpec, error) {
	var result []metaconfig.CallableFallbackSpec
	err := metaconfig.LoadFS(files, pattern, func(name string, raw []byte) error {
		var data yamlFallbackData
		if err := metaconfig.DecodeStrict(raw, name, &data); err != nil {
			return err
		}
		if err := metaconfig.ValidateSchema(data.SchemaVersion); err != nil {
			return err
		}
		language, err := LanguageFromFallbackFilename(name)
		if err != nil {
			return err
		}
		fallbacks, err := metaconfig.ValidateCallableFallbacks(data.CallableFallbacks, language)
		if err != nil {
			return err
		}
		for index := range fallbacks {
			fallbacks[index].Language = language
		}
		result = append(result, fallbacks...)
		return nil
	})
	return result, err
}

// LoadCallableSpecs loads and validates callable metadata from sorted YAML files.
func LoadCallableSpecs(files fs.FS, pattern string) ([]metaconfig.CallableSpec, error) {
	var result []metaconfig.CallableSpec
	catalogs, err := LoadLanguageCatalog(files, pattern)
	if err != nil {
		return nil, err
	}
	for _, languageCatalog := range catalogs {
		result = append(result, languageCatalog.Callables...)
	}
	return result, nil
}

// LanguageFromDataFilename extracts a language identifier from data_<lang>.yaml.
func LanguageFromDataFilename(name string) (string, error) {
	return languageFromFilename(name, "data_")
}

// LanguageFromFallbackFilename extracts a language identifier from fallback_<lang>.yaml.
func LanguageFromFallbackFilename(name string) (string, error) {
	return languageFromFilename(name, "fallback_")
}

func languageFromFilename(name, prefix string) (string, error) {
	base := path.Base(name)
	if !strings.HasPrefix(base, prefix) || !strings.HasSuffix(base, ".yaml") {
		return "", fmt.Errorf("invalid catalog filename %q", name)
	}
	language := strings.TrimSuffix(strings.TrimPrefix(base, prefix), ".yaml")
	if language == "" {
		return "", fmt.Errorf("catalog filename %q has empty language", name)
	}
	return language, nil
}
