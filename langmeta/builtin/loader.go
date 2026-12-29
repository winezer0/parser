package builtin

import (
	"embed"
	"fmt"
	"path"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/internal/metaconfig"
)

//go:embed data_*.yaml
var dataFiles embed.FS

type yamlBuiltinData struct {
	SchemaVersion            int `yaml:"schema_version"`
	metaconfig.SymbolCatalog `yaml:",inline"`
}

func init() {
	err := metaconfig.LoadFS(dataFiles, "data_*.yaml", func(name string, raw []byte) error {
		var data yamlBuiltinData
		if err := metaconfig.DecodeStrict(raw, name, &data); err != nil {
			return err
		}
		if err := metaconfig.ValidateSchema(data.SchemaVersion); err != nil {
			return err
		}
		language := strings.TrimSuffix(strings.TrimPrefix(path.Base(name), "data_"), ".yaml")
		entries := make(map[string]map[basetypes.NodeKind]*basetypes.ArityRange, len(data.Symbols))
		asyncArguments := make(map[string]map[basetypes.NodeKind]int)
		callables := make(map[string]map[basetypes.NodeKind]Callable)
		for _, symbol := range data.Symbols {
			kind := basetypes.NodeKind(symbol.Kind)
			if symbol.Name == "" || !basetypes.ValidNodeKind(kind) {
				return fmt.Errorf("invalid builtin symbol %q with kind %q", symbol.Name, symbol.Kind)
			}
			key := symbol.Name
			if symbol.Receiver != "" {
				key = symbol.Receiver + "." + symbol.Name
			}
			if entries[key] == nil {
				entries[key] = make(map[basetypes.NodeKind]*basetypes.ArityRange)
			}
			if _, exists := entries[key][kind]; exists {
				return fmt.Errorf("duplicate builtin symbol %q with kind %q", key, kind)
			}
			arity, err := metaconfig.ConvertArity(symbol.Arity)
			if err != nil {
				return fmt.Errorf("invalid builtin arity for %q: %w", key, err)
			}
			if err := metaconfig.ValidateSymbolContract(symbol, arity, name); err != nil {
				return err
			}
			entries[key][kind] = arity
			if callables[key] == nil {
				callables[key] = make(map[basetypes.NodeKind]Callable)
			}
			callables[key][kind] = Callable{Availability: symbol.Availability, ReturnTypes: append([]string(nil), symbol.ReturnTypes...), ContentModel: symbol.ContentModel}
			if err := metaconfig.ValidateAsyncPayloadArgument(symbol.AsyncPayloadArgument, arity, name); err != nil {
				return err
			}
			if symbol.AsyncPayloadArgument > 0 {
				asyncArguments[key] = map[basetypes.NodeKind]int{kind: symbol.AsyncPayloadArgument}
			}
		}
		registerSymbols(language, entries, asyncArguments, callables)
		return nil
	})
	if err != nil {
		panic(err)
	}
}
