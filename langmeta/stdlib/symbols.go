package stdlib

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
	"sync"

	"github.com/winezer0/parser/basetypes"
)

// CatalogVersion identifies the standard-library symbol catalog used by
// resolver enrichment. It is part of the index freshness contract.
const CatalogVersion = 1

var (
	catalogFingerprintOnce sync.Once
	catalogFingerprint     string
)

// CatalogFingerprint changes whenever the effective standard-library symbol
// metadata changes, including receiver types and argument ranges.
func CatalogFingerprint() string {
	catalogFingerprintOnce.Do(func() {
		payload, err := json.Marshal(struct {
			Functions map[string]Function `json:"functions"`
			Factories map[string]Factory  `json:"factories"`
			Methods   map[string]Method   `json:"methods"`
		}{functionIndex, factoryIndex, methodIndex})
		if err != nil {
			catalogFingerprint = "unavailable"
			return
		}
		digest := sha256.Sum256(payload)
		catalogFingerprint = hex.EncodeToString(digest[:])
	})
	return catalogFingerprint
}

// Function describes an exact standard-library function.
type Function struct {
	Language    string
	PackagePath string
	Name        string
	Kind        basetypes.NodeKind
	ArgCount    *basetypes.ArityRange
}

// Factory describes an exact standard-library function and its receiver return type.
type Factory struct {
	Function
	ReturnType string
}

// Method describes an exact standard-library receiver method.
type Method struct {
	Language     string
	PackagePath  string
	ReceiverType string
	Name         string
	Kind         basetypes.NodeKind
	ArgCount     *basetypes.ArityRange
	ParamTypes   []string
}

var (
	functionIndex = map[string]Function{}
	factoryIndex  = map[string]Factory{}
	methodIndex   = map[string]Method{}
	methodsByName = map[string][]Method{}
)

// LookupFunction returns an exact standard-library function.
func LookupFunction(language, packagePath, name string) (Function, bool) {
	function, ok := functionIndex[symbolKey(language, canonicalPackagePath(language, packagePath), name)]
	return function, ok
}

// LookupFunctionByName returns a function only when its package is unambiguous.
func LookupFunctionByName(language, name string) (Function, bool) {
	var found Function
	count := 0
	for _, function := range functionIndex {
		if function.Language != language || function.Name != name {
			continue
		}
		found = function
		count++
	}
	return found, count == 1
}

// LookupReceiverMethod returns an exact standard-library receiver method.
func LookupReceiverMethod(language, packagePath, receiverType, method string) (Method, bool) {
	methodValue, ok := methodIndex[symbolKey(language, canonicalPackagePath(language, packagePath), receiverType, method)]
	return methodValue, ok
}

// LookupReceiverMethodsByName returns all standard-library receiver methods
// with the given language and method name. Results are deterministic.
func LookupReceiverMethodsByName(language, name string) []Method {
	if language == "" || name == "" {
		return nil
	}
	methods := methodsByName[symbolKey(language, name)]
	return append([]Method(nil), methods...)
}

// LookupReceiverMethodByReceiver returns a method when its package is
// unambiguous for the language, receiver, and method name.
func LookupReceiverMethodByReceiver(language, receiverType, name string) (Method, bool) {
	var found Method
	count := 0
	for _, method := range methodsByName[symbolKey(language, name)] {
		if method.ReceiverType != receiverType {
			continue
		}
		found = method
		count++
	}
	return found, count == 1
}

// LookupFactoryReturn returns the receiver type produced by an exact standard-library factory.
func LookupFactoryReturn(language, packagePath, function string) (Factory, bool) {
	factory, ok := factoryIndex[symbolKey(language, canonicalPackagePath(language, packagePath), function)]
	return factory, ok
}

// LookupCallable returns whether an exact standard-library function or receiver method is catalogued.
func LookupCallable(language, packagePath, receiverType, name string) bool {
	if receiverType != "" {
		_, ok := LookupReceiverMethod(language, packagePath, receiverType, name)
		return ok
	}
	_, ok := LookupFunction(language, packagePath, name)
	return ok
}

// ArityCompatible reports whether a call arity can be accepted by a catalogued symbol.
func ArityCompatible(expected, actual *basetypes.ArityRange) bool {
	if expected == nil || actual == nil {
		return true
	}
	return expected.Intersects(*actual)
}

func symbolKey(parts ...string) string {
	key := ""
	for _, part := range parts {
		key += part + "\x00"
	}
	return key
}

func canonicalPackagePath(language, packagePath string) string {
	if (language == basetypes.LanguageJavaScript || language == basetypes.LanguageTypeScript) && strings.HasPrefix(packagePath, "node:") {
		return strings.TrimPrefix(packagePath, "node:")
	}
	return packagePath
}

func init() {
	functions := append([]Function(nil), standardFunctions...)
	for _, values := range [][]Function{
		standardFunctionsC, standardFunctionsCpp, standardFunctionsCSharp,
		standardFunctionsJava, standardFunctionsJavaScript, standardFunctionsTypeScript,
		standardFunctionsPython, standardFunctionsPHP, standardFunctionsKotlin,
		standardFunctionsRust, standardFunctionsRuby,
	} {
		functions = append(functions, values...)
	}
	for _, function := range functions {
		key := symbolKey(function.Language, function.PackagePath, function.Name)
		if _, exists := functionIndex[key]; exists {
			panic("duplicate standard-library function metadata")
		}
		functionIndex[key] = function
	}
	factories := append([]Factory(nil), standardFactories...)
	for _, values := range [][]Factory{
		standardFactoriesC, standardFactoriesCpp, standardFactoriesCSharp,
		standardFactoriesJava, standardFactoriesJavaScript, standardFactoriesTypeScript,
		standardFactoriesPython, standardFactoriesPHP, standardFactoriesKotlin,
		standardFactoriesRust, standardFactoriesRuby,
	} {
		factories = append(factories, values...)
	}
	for _, factory := range factories {
		key := symbolKey(factory.Language, factory.PackagePath, factory.Name)
		if _, exists := factoryIndex[key]; exists {
			panic("duplicate standard-library factory metadata")
		}
		factoryIndex[key] = factory
		if _, exists := functionIndex[key]; exists {
			panic("duplicate standard-library function metadata")
		}
		functionIndex[key] = factory.Function
	}
	methods := append([]Method(nil), standardMethods...)
	for _, values := range [][]Method{
		standardMethodsC, standardMethodsCpp, standardMethodsCSharp,
		standardMethodsJava, standardMethodsJavaScript, standardMethodsTypeScript,
		standardMethodsPython, standardMethodsPHP, standardMethodsKotlin,
		standardMethodsRust, standardMethodsRuby,
	} {
		methods = append(methods, values...)
	}
	for _, method := range methods {
		key := symbolKey(method.Language, method.PackagePath, method.ReceiverType, method.Name)
		if _, exists := methodIndex[key]; exists {
			panic("duplicate standard-library method metadata")
		}
		methodIndex[key] = method
		nameKey := symbolKey(method.Language, method.Name)
		methodsByName[nameKey] = append(methodsByName[nameKey], method)
	}
	for key := range methodsByName {
		sort.Slice(methodsByName[key], func(i, j int) bool {
			if methodsByName[key][i].PackagePath != methodsByName[key][j].PackagePath {
				return methodsByName[key][i].PackagePath < methodsByName[key][j].PackagePath
			}
			return methodsByName[key][i].ReceiverType < methodsByName[key][j].ReceiverType
		})
	}
}
