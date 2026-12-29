package stdlib

import (
	"embed"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/internal/catalog"
	"github.com/winezer0/parser/langmeta/internal/matcher"
)

//go:embed data_*.yaml fallback_*.yaml
var dataFiles embed.FS

var (
	stdlibTable = map[string]matcher.RuleSet{}
)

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
	for _, languageCatalog := range catalogs {
		stdlibTable[languageCatalog.Language] = matcher.RuleSet{Normalization: languageCatalog.Normalization, Rules: languageCatalog.PackageRules}
		groups := catalog.GroupCallables(languageCatalog.Callables)
		for _, spec := range groups.Functions {
			functions = append(functions, Function{Availability: spec.Availability, ContentModel: spec.ContentModel, AsyncDeferredCallbackArgument: spec.AsyncDeferredCallbackArgument, AsyncCommunication: spec.AsyncCommunication, AsyncCallbackArgument: spec.AsyncCallbackArgument, AsyncPayloadArgument: spec.AsyncPayloadArgument, Language: spec.Language, PackagePath: spec.Package, Name: spec.Name, Kind: basetypes.KindFunction, ArgCount: spec.Arity, ReturnTypes: append([]string(nil), spec.ReturnTypes...)})
			functions[len(functions)-1].Signatures = spec.Signatures
			functions[len(functions)-1].ParamTypes = append([]string(nil), spec.ParamTypes...)
		}
		for _, spec := range groups.Factories {

			factories = append(factories, Factory{Function: Function{Availability: spec.Availability, ContentModel: spec.ContentModel, AsyncDeferredCallbackArgument: spec.AsyncDeferredCallbackArgument, AsyncCommunication: spec.AsyncCommunication, AsyncCallbackArgument: spec.AsyncCallbackArgument, AsyncPayloadArgument: spec.AsyncPayloadArgument, Language: spec.Language, PackagePath: spec.Package, Name: spec.Name, Kind: basetypes.KindFunction, ArgCount: spec.Arity, ReturnTypes: append([]string(nil), spec.ReturnTypes...)}, AwaitedReturnType: spec.AwaitedReturnType, ReturnPackage: spec.ReturnPackage, ElementsFromArguments: spec.ElementsFromArguments})
			factories[len(factories)-1].Signatures = spec.Signatures
			factories[len(factories)-1].ParamTypes = append([]string(nil), spec.ParamTypes...)
		}
		for _, spec := range groups.Methods {
			methods = append(methods, Method{Availability: spec.Availability, TypeParameters: append([]string(nil), spec.TypeParameters...), ContentModel: spec.ContentModel, AsyncStartsReceiver: spec.AsyncStartsReceiver, AsyncReturnsReceiverCallback: spec.AsyncReturnsReceiverCallback, AsyncCallbackArgument: spec.AsyncCallbackArgument, AsyncPayloadReceiver: spec.AsyncPayloadReceiver, AsyncPayloadArgument: spec.AsyncPayloadArgument, Language: spec.Language, PackagePath: spec.Package, ReceiverType: spec.Receiver, Name: spec.Name, Kind: basetypes.KindMethod, ArgCount: spec.Arity, ReturnTypes: append([]string(nil), spec.ReturnTypes...), ParamTypes: append([]string(nil), spec.ParamTypes...), InvokesReceiver: spec.InvokesReceiver})
			methods[len(methods)-1].AwaitedReturnType = spec.AwaitedReturnType
			methods[len(methods)-1].Signatures = spec.Signatures
			methods[len(methods)-1].ReturnPackage = spec.ReturnPackage
			methods[len(methods)-1].ReceiverPackage = spec.ReceiverPackage
		}
		for _, spec := range languageCatalog.Types {
			types = append(types, Type{Language: languageCatalog.Language, PackagePath: spec.Package, Name: spec.Name, TypeParameters: append([]string(nil), spec.TypeParameters...), FunctionalMethod: spec.FunctionalMethod})
		}
		for _, spec := range languageCatalog.Fields {
			fields = append(fields, Field{Language: languageCatalog.Language, PackagePath: spec.Package, ReceiverType: spec.Receiver, Name: spec.Name, Type: spec.Type})
		}
		for _, spec := range languageCatalog.Globals {
			globals = append(globals, Global{Language: languageCatalog.Language, PackagePath: spec.Package, Qualifier: spec.Qualifier, Name: spec.Name, Kind: basetypes.NodeKind(spec.Kind), Visibility: Visibility(spec.Visibility), Environment: basetypes.RuntimeEnvironment(spec.Environment)})
		}
	}
	fallbackSpecs, err := catalog.LoadCallableFallbackSpecs(dataFiles, "fallback_*.yaml")
	if err != nil {
		panic(err)
	}
	callableFallbacks := make([]CallableFallback, 0, len(fallbackSpecs))
	for _, spec := range fallbackSpecs {
		callableFallbacks = append(callableFallbacks, CallableFallback{Language: spec.Language, PackagePath: spec.Package, Kind: basetypes.NodeKind(spec.Kind)})
	}
	buildIndexes(functions, factories, methods, types, fields, globals, callableFallbacks)
}
