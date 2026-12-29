package externalapi

import (
	"embed"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/internal/catalog"
	"github.com/winezer0/parser/langmeta/internal/metaconfig"
)

//go:embed data_*.yaml
var dataFiles embed.FS

func init() {
	var functions []Function
	var factories []Factory
	var methods []Method
	var types []Type
	var fields []Field
	var globals []Global
	catalogs, err := catalog.LoadLanguageCatalog(dataFiles, "data_*.yaml")
	if err != nil {
		panic(err)
	}
	var specs []metaconfig.CallableSpec
	for _, languageCatalog := range catalogs {
		for _, header := range languageCatalog.Headers {
			catalogHeaders = append(catalogHeaders, Header{Language: languageCatalog.Language, Path: header.Path, PackagePath: header.Package, Namespace: header.Namespace})
		}
		specs = append(specs, languageCatalog.Callables...)
		for _, spec := range languageCatalog.Types {
			types = append(types, Type{Language: languageCatalog.Language, PackagePath: spec.Package, Name: spec.Name})
		}
		for _, spec := range languageCatalog.Fields {
			fields = append(fields, Field{Language: languageCatalog.Language, PackagePath: spec.Package, ReceiverType: spec.Receiver, Name: spec.Name, Type: spec.Type})
		}
		for _, spec := range languageCatalog.Globals {
			globals = append(globals, Global{Language: languageCatalog.Language, PackagePath: spec.Package, Name: spec.Name, Kind: basetypes.NodeKind(spec.Kind)})
		}
	}
	groups := catalog.GroupCallables(specs)
	if err := metaconfig.ValidateSingleSignatureCatalog(specs, "external API catalog"); err != nil {
		panic(err)
	}
	for _, spec := range groups.Functions {
		functions = append(functions, Function{Availability: spec.Availability, ContentModel: spec.ContentModel, Language: spec.Language, PackagePath: spec.Package, Name: spec.Name, Kind: basetypes.KindFunction, ArgCount: spec.Arity, ReturnTypes: append([]string(nil), spec.ReturnTypes...)})
	}
	for _, spec := range groups.Factories {

		factories = append(factories, Factory{Function: Function{Availability: spec.Availability, ContentModel: spec.ContentModel, Language: spec.Language, PackagePath: spec.Package, Name: spec.Name, Kind: basetypes.KindFunction, ArgCount: spec.Arity, ReturnTypes: append([]string(nil), spec.ReturnTypes...)}, AwaitedReturnType: spec.AwaitedReturnType, ReturnPackage: spec.ReturnPackage})
	}
	for _, spec := range groups.Methods {
		methods = append(methods, Method{Availability: spec.Availability, ContentModel: spec.ContentModel, Language: spec.Language, PackagePath: spec.Package, ReceiverType: spec.Receiver, Name: spec.Name, Kind: basetypes.KindMethod, ArgCount: spec.Arity, ReturnTypes: append([]string(nil), spec.ReturnTypes...), ParamTypes: append([]string(nil), spec.ParamTypes...)})
		methods[len(methods)-1].AwaitedReturnType = spec.AwaitedReturnType
		methods[len(methods)-1].ReturnPackage = spec.ReturnPackage
		methods[len(methods)-1].ReceiverPackage = spec.ReceiverPackage
	}
	buildCatalog(functions, factories, methods, types, fields, globals)
}
