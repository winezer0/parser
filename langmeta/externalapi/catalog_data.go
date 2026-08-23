package externalapi

import "github.com/winezer0/parser/basetypes"

var externalFunctions = []Function{
	{Language: basetypes.LanguagePython, PackagePath: "requests", Name: "get", Kind: basetypes.KindFunction, ArgCount: arityRange(1, -1)},
	{Language: basetypes.LanguagePython, PackagePath: "requests", Name: "post", Kind: basetypes.KindFunction, ArgCount: arityRange(1, -1)},
	{Language: basetypes.LanguagePython, PackagePath: "requests", Name: "request", Kind: basetypes.KindFunction, ArgCount: arityRange(2, -1)},
	{Language: basetypes.LanguageJavaScript, PackagePath: "axios", Name: "get", Kind: basetypes.KindFunction, ArgCount: arityRange(1, -1)},
	{Language: basetypes.LanguageJavaScript, PackagePath: "axios", Name: "post", Kind: basetypes.KindFunction, ArgCount: arityRange(1, -1)},
	{Language: basetypes.LanguageTypeScript, PackagePath: "axios", Name: "get", Kind: basetypes.KindFunction, ArgCount: arityRange(1, -1)},
	{Language: basetypes.LanguageTypeScript, PackagePath: "axios", Name: "post", Kind: basetypes.KindFunction, ArgCount: arityRange(1, -1)},
}

var externalFactories = []Factory{
	{Function: Function{Language: basetypes.LanguageGo, PackagePath: "github.com/gin-gonic/gin", Name: "Default", Kind: basetypes.KindFunction, ArgCount: exactArity(0)}, ReturnType: "Engine"},
	{Function: Function{Language: basetypes.LanguageGo, PackagePath: "github.com/gin-gonic/gin", Name: "New", Kind: basetypes.KindFunction, ArgCount: exactArity(0)}, ReturnType: "Engine"},
	{Function: Function{Language: basetypes.LanguageGo, PackagePath: "github.com/gorilla/mux", Name: "NewRouter", Kind: basetypes.KindFunction, ArgCount: exactArity(0)}, ReturnType: "Router"},
	{Function: Function{Language: basetypes.LanguageGo, PackagePath: "github.com/go-redis/redis/v8", Name: "NewClient", Kind: basetypes.KindFunction, ArgCount: exactArity(1)}, ReturnType: "Client"},
	{Function: Function{Language: basetypes.LanguageGo, PackagePath: "gorm.io/gorm", Name: "Open", Kind: basetypes.KindFunction, ArgCount: exactArity(2)}, ReturnType: "DB"},
}

var externalMethods = []Method{
	{Language: basetypes.LanguageGo, PackagePath: "github.com/gin-gonic/gin", ReceiverType: "Engine", Name: "GET", Kind: basetypes.KindMethod, ArgCount: arityRange(2, -1)},
	{Language: basetypes.LanguageGo, PackagePath: "github.com/gin-gonic/gin", ReceiverType: "Engine", Name: "POST", Kind: basetypes.KindMethod, ArgCount: arityRange(2, -1)},
	{Language: basetypes.LanguageGo, PackagePath: "github.com/gin-gonic/gin", ReceiverType: "Engine", Name: "Use", Kind: basetypes.KindMethod, ArgCount: arityRange(1, -1)},
	{Language: basetypes.LanguageGo, PackagePath: "github.com/gin-gonic/gin", ReceiverType: "Engine", Name: "Run", Kind: basetypes.KindMethod, ArgCount: arityRange(0, -1)},
	{Language: basetypes.LanguageGo, PackagePath: "github.com/gorilla/mux", ReceiverType: "Router", Name: "HandleFunc", Kind: basetypes.KindMethod, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "github.com/gorilla/mux", ReceiverType: "Router", Name: "Methods", Kind: basetypes.KindMethod, ArgCount: arityRange(1, -1)},
	{Language: basetypes.LanguageGo, PackagePath: "github.com/go-redis/redis/v8", ReceiverType: "Client", Name: "Get", Kind: basetypes.KindMethod, ArgCount: exactArity(2)},
	{Language: basetypes.LanguageGo, PackagePath: "github.com/go-redis/redis/v8", ReceiverType: "Client", Name: "Set", Kind: basetypes.KindMethod, ArgCount: arityRange(3, 4)},
	{Language: basetypes.LanguageGo, PackagePath: "gorm.io/gorm", ReceiverType: "DB", Name: "Exec", Kind: basetypes.KindMethod, ArgCount: arityRange(1, -1)},
	{Language: basetypes.LanguageGo, PackagePath: "gorm.io/gorm", ReceiverType: "DB", Name: "Raw", Kind: basetypes.KindMethod, ArgCount: arityRange(1, -1)},
	{Language: basetypes.LanguageGo, PackagePath: "gorm.io/gorm", ReceiverType: "DB", Name: "Where", Kind: basetypes.KindMethod, ArgCount: arityRange(1, -1)},
}

func exactArity(count int) *basetypes.ArityRange {
	value := basetypes.ExactArity(count)
	return &value
}

func arityRange(min, max int) *basetypes.ArityRange {
	var maximum *int
	if max >= min {
		maximum = &max
	}
	value, err := basetypes.NewArityRange(min, maximum)
	if err != nil {
		panic(err)
	}
	return &value
}
