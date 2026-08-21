package stdlib

import "github.com/winezer0/parser/basetypes"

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
}

var (
	functionIndex = map[string]Function{}
	factoryIndex  = map[string]Factory{}
	methodIndex   = map[string]Method{}
)

// LookupFunction returns an exact standard-library function.
func LookupFunction(language, packagePath, name string) (Function, bool) {
	function, ok := functionIndex[symbolKey(language, packagePath, name)]
	return function, ok
}

// LookupReceiverMethod returns an exact standard-library receiver method.
func LookupReceiverMethod(language, packagePath, receiverType, method string) (Method, bool) {
	methodValue, ok := methodIndex[symbolKey(language, packagePath, receiverType, method)]
	return methodValue, ok
}

// LookupFactoryReturn returns the receiver type produced by an exact standard-library factory.
func LookupFactoryReturn(language, packagePath, function string) (Factory, bool) {
	factory, ok := factoryIndex[symbolKey(language, packagePath, function)]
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

func init() {
	for _, function := range standardFunctions {
		key := symbolKey(function.Language, function.PackagePath, function.Name)
		if _, exists := functionIndex[key]; exists {
			panic("duplicate standard-library function metadata")
		}
		functionIndex[key] = function
	}
	for _, factory := range standardFactories {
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
	for _, method := range standardMethods {
		key := symbolKey(method.Language, method.PackagePath, method.ReceiverType, method.Name)
		if _, exists := methodIndex[key]; exists {
			panic("duplicate standard-library method metadata")
		}
		methodIndex[key] = method
	}
}
