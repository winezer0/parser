package externalapi

import (
	"embed"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/internal/catalog"
)

//go:embed data_*.yaml
var dataFiles embed.FS

func init() {
	var functions []Function
	var factories []Factory
	var methods []Method
	specs, err := catalog.LoadCallableSpecs(dataFiles, "data_*.yaml")
	if err != nil {
		panic(err)
	}
	groups := catalog.GroupCallables(specs)
	for _, spec := range groups.Functions {
		functions = append(functions, Function{Language: spec.Language, PackagePath: spec.Package, Name: spec.Name, Kind: basetypes.KindFunction, ArgCount: spec.Arity})
	}
	for _, spec := range groups.Factories {
		factories = append(factories, Factory{Function: Function{Language: spec.Language, PackagePath: spec.Package, Name: spec.Name, Kind: basetypes.KindFunction, ArgCount: spec.Arity}, ReturnType: spec.ReturnType})
	}
	for _, spec := range groups.Methods {
		methods = append(methods, Method{Language: spec.Language, PackagePath: spec.Package, ReceiverType: spec.Receiver, Name: spec.Name, Kind: basetypes.KindMethod, ArgCount: spec.Arity, ParamTypes: append([]string(nil), spec.ParamTypes...)})
	}
	buildCatalog(functions, factories, methods)
}
