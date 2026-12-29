package stdlib

import (
	"encoding/json"
	"sort"
	"sync"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/callshape"
	"github.com/winezer0/parser/langmeta/internal/stdlibglobal"

	"github.com/winezer0/parser/contenthash"
)

// CatalogVersion identifies the standard-library symbol catalog used by
// resolver enrichment. It is part of the index freshness contract.
const CatalogVersion = 33

var (
	catalogFingerprintOnce sync.Once
	catalogFingerprint     string
)

// CatalogFingerprint changes whenever the effective standard-library symbol
// metadata changes, including receiver types and argument ranges.
func CatalogFingerprint() string {
	catalogFingerprintOnce.Do(func() {
		payload, err := json.Marshal(struct {
			Functions         map[string]Function         `json:"functions"`
			Factories         map[string]Factory          `json:"factories"`
			Methods           map[string]Method           `json:"methods"`
			Globals           map[string]Global           `json:"globals"`
			Types             map[string]Type             `json:"types"`
			CallableFallbacks map[string]CallableFallback `json:"callable_fallbacks"`
		}{functionIndex, factoryIndex, methodIndex, stdlibglobal.Snapshot(), typeIndex, callableFallbackIndex})
		if err != nil {
			catalogFingerprint = "unavailable"
			return
		}
		catalogFingerprint = contenthash.FullHex(payload)
	})
	return catalogFingerprint
}

// Function describes an exact standard-library function.
type Function struct {
	Signatures                    []callshape.Signature
	ParamTypes                    []string
	Availability                  basetypes.CallableAvailability
	ContentModel                  *basetypes.ContentModel
	AsyncDeferredCallbackArgument int
	AsyncCommunication            basetypes.AsyncCommunicationProtocol
	AsyncCallbackArgument         int
	AsyncPayloadArgument          int
	Language                      string
	PackagePath                   string
	Name                          string
	Kind                          basetypes.NodeKind
	ArgCount                      *basetypes.ArityRange
	ReturnTypes                   []string
}

// Type describes an exact exported standard-library type.
type Type struct {
	TypeParameters   []string
	FunctionalMethod string
	Language         string
	PackagePath      string
	Name             string
}

// Factory describes an exact standard-library function and its receiver return type.
type Factory struct {
	Function
	AwaitedReturnType     string
	ReturnPackage         string
	ElementsFromArguments bool
}

// Method describes an exact standard-library receiver method.
type Method struct {
	Signatures                   []callshape.Signature
	Availability                 basetypes.CallableAvailability
	TypeParameters               []string
	ReceiverPackage              string
	AwaitedReturnType            string
	ReturnPackage                string
	ContentModel                 *basetypes.ContentModel
	AsyncStartsReceiver          bool
	AsyncReturnsReceiverCallback bool
	AsyncPayloadReceiver         bool
	AsyncCallbackArgument        int
	AsyncPayloadArgument         int
	Language                     string
	PackagePath                  string
	ReceiverType                 string
	Name                         string
	Kind                         basetypes.NodeKind
	ArgCount                     *basetypes.ArityRange
	ReturnTypes                  []string
	ParamTypes                   []string
	InvokesReceiver              bool
}

// CallableFallback permits low-confidence materialization within one exact package.
type CallableFallback struct {
	Language    string
	PackagePath string
	Kind        basetypes.NodeKind
}

// Field describes a typed standard-library receiver field.
type Field struct {
	Language     string
	PackagePath  string
	ReceiverType string
	Name         string
	Type         string
}

// Global describes a platform-provided symbol with an optional source qualifier.
type Global = stdlibglobal.Global

// Visibility identifies the evidence required before a global is available.
type Visibility = stdlibglobal.Visibility

const (
	VisibilityGlobal    = stdlibglobal.VisibilityGlobal
	VisibilityPrelude   = stdlibglobal.VisibilityPrelude
	VisibilityImported  = stdlibglobal.VisibilityImported
	VisibilityQualified = stdlibglobal.VisibilityQualified
	VisibilityRuntime   = stdlibglobal.VisibilityRuntime
)

// FunctionCandidate is a non-authoritative standard-library function discovery result.
type FunctionCandidate struct {
	Function Function
}

// MethodCandidate is a non-authoritative standard-library receiver-method discovery result.
type MethodCandidate struct {
	Method Method
}

var (
	functionIndex         = map[string]Function{}
	functionsByName       = map[string][]Function{}
	factoryIndex          = map[string]Factory{}
	methodIndex           = map[string]Method{}
	methodsByName         = map[string][]Method{}
	fieldIndex            = map[string]Field{}
	typeIndex             = map[string]Type{}
	callableFallbackIndex = map[string]CallableFallback{}
)

// AllowsCallableFallback reports whether an exact package permits this callable kind.
func AllowsCallableFallback(language, packagePath string, kind basetypes.NodeKind) bool {
	_, ok := callableFallbackIndex[symbolKey(language, canonicalPackagePath(language, packagePath), string(kind))]
	return ok
}

// LookupType returns an exact standard-library type.
func LookupType(language, packagePath, name string) (Type, bool) {
	typeValue, ok := typeIndex[symbolKey(language, canonicalPackagePath(language, packagePath), name)]
	return typeValue, ok
}

// LookupGlobal returns an exact package-qualified standard-library global.
func LookupGlobal(language, packagePath, name string) (Global, bool) {
	return stdlibglobal.Lookup(language, packagePath, name)
}

// LookupFunction returns an exact standard-library function.
func LookupFunction(language, packagePath, name string) (Function, bool) {
	function, ok := functionIndex[symbolKey(language, canonicalPackagePath(language, packagePath), name)]
	return function, ok
}

// FindFunctionCandidatesByName returns deterministic non-authoritative candidates.
func FindFunctionCandidatesByName(language, name string) []FunctionCandidate {
	if language == "" || name == "" {
		return nil
	}
	functions := functionsByName[symbolKey(language, name)]
	result := make([]FunctionCandidate, 0, len(functions))
	for _, function := range functions {
		result = append(result, FunctionCandidate{Function: function})
	}
	return result
}

// LookupReceiverMethod returns an exact standard-library receiver method.
func LookupReceiverMethod(language, packagePath, receiverType, method string) (Method, bool) {
	methodValue, ok := methodIndex[symbolKey(language, canonicalPackagePath(language, packagePath), receiverType, method)]
	return methodValue, ok
}

// FindReceiverMethodCandidatesByName returns deterministic non-authoritative method candidates.
func FindReceiverMethodCandidatesByName(language, name string) []MethodCandidate {
	if language == "" || name == "" {
		return nil
	}
	methods := methodsByName[symbolKey(language, name)]
	result := make([]MethodCandidate, 0, len(methods))
	for _, method := range methods {
		result = append(result, MethodCandidate{Method: method})
	}
	return result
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

// LookupFieldType returns the exact standard-library receiver field type.
func LookupFieldType(language, packagePath, receiverType, name string) (string, bool) {
	field, ok := fieldIndex[symbolKey(language, canonicalPackagePath(language, packagePath), receiverType, name)]
	return field.Type, ok
}

func symbolKey(parts ...string) string {
	key := ""
	for _, part := range parts {
		key += part + "\x00"
	}
	return key
}

func canonicalPackagePath(language, packagePath string) string {
	return stdlibglobal.CanonicalPackagePath(language, packagePath)
}

// CanonicalPackagePath returns the catalog-normalized package identity.
func CanonicalPackagePath(language, packagePath string) string {
	return stdlibglobal.CanonicalPackagePath(language, packagePath)
}

func buildIndexes(functions []Function, factories []Factory, methods []Method, types []Type, fields []Field, globals []Global, callableFallbacks []CallableFallback) {
	for _, function := range functions {
		key := symbolKey(function.Language, function.PackagePath, function.Name)
		if _, exists := functionIndex[key]; exists {
			panic("duplicate standard-library function metadata")
		}
		functionIndex[key] = function
		functionsByName[symbolKey(function.Language, function.Name)] = append(functionsByName[symbolKey(function.Language, function.Name)], function)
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
		functionsByName[symbolKey(factory.Language, factory.Name)] = append(functionsByName[symbolKey(factory.Language, factory.Name)], factory.Function)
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
	for _, field := range fields {
		key := symbolKey(field.Language, field.PackagePath, field.ReceiverType, field.Name)
		if _, exists := fieldIndex[key]; exists {
			panic("duplicate standard-library field metadata")
		}
		fieldIndex[key] = field
	}
	for _, typeValue := range types {
		key := symbolKey(typeValue.Language, canonicalPackagePath(typeValue.Language, typeValue.PackagePath), typeValue.Name)
		if _, exists := typeIndex[key]; exists {
			panic("duplicate standard-library type metadata")
		}
		typeIndex[key] = typeValue
	}
	for _, fallback := range callableFallbacks {
		fallback.PackagePath = canonicalPackagePath(fallback.Language, fallback.PackagePath)
		key := symbolKey(fallback.Language, fallback.PackagePath, string(fallback.Kind))
		if _, exists := callableFallbackIndex[key]; exists {
			panic("duplicate standard-library callable fallback metadata")
		}
		callableFallbackIndex[key] = fallback
	}
	stdlibglobal.Build(globals)
	for key := range methodsByName {
		sort.Slice(methodsByName[key], func(i, j int) bool {
			if methodsByName[key][i].PackagePath != methodsByName[key][j].PackagePath {
				return methodsByName[key][i].PackagePath < methodsByName[key][j].PackagePath
			}
			return methodsByName[key][i].ReceiverType < methodsByName[key][j].ReceiverType
		})
	}
	for key := range functionsByName {
		sort.Slice(functionsByName[key], func(i, j int) bool {
			return functionsByName[key][i].PackagePath < functionsByName[key][j].PackagePath
		})
	}
}
