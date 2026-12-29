// Package externalapi provides exact metadata for selected third-party APIs.
//
// The catalog is intentionally independent from the standard-library catalog.
// An entry is enrichment evidence only: callers must not reject an otherwise
// structured dependency edge merely because its API is not catalogued.
package externalapi

import (
	"encoding/json"
	"sort"
	"strings"
	"sync"

	"github.com/winezer0/parser/basetypes"

	"github.com/winezer0/parser/contenthash"
)

// CatalogVersion identifies the embedded third-party API catalog.
const CatalogVersion = 19

// Function describes an exact third-party package function.
type Function struct {
	Availability basetypes.CallableAvailability
	ContentModel *basetypes.ContentModel
	Language     string
	PackagePath  string
	Name         string
	Kind         basetypes.NodeKind
	ArgCount     *basetypes.ArityRange
	ReturnTypes  []string
}

// Type describes an exact exported third-party type.
type Type struct {
	Language    string
	PackagePath string
	Name        string
}

// Factory describes a package function and the receiver type it produces.
type Factory struct {
	Function
	AwaitedReturnType string
	ReturnPackage     string
}

// Method describes an exact third-party receiver method.
type Method struct {
	Availability      basetypes.CallableAvailability
	ReceiverPackage   string
	AwaitedReturnType string
	ReturnPackage     string
	ContentModel      *basetypes.ContentModel
	Language          string
	PackagePath       string
	ReceiverType      string
	Name              string
	Kind              basetypes.NodeKind
	ArgCount          *basetypes.ArityRange
	ReturnTypes       []string
	ParamTypes        []string
}

// Field describes an exact typed third-party receiver field.
type Field struct {
	Language     string
	PackagePath  string
	ReceiverType string
	Name         string
	Type         string
}

// Global describes an exact third-party package value.
type Global struct {
	Language    string
	PackagePath string
	Name        string
	Kind        basetypes.NodeKind
}

// MethodCandidate is a non-authoritative third-party receiver-method discovery result.
type MethodCandidate struct {
	Method Method
}

var (
	thirdPartyFunctions []Function
	thirdPartyFactories []Factory
	thirdPartyMethods   []Method
	fingerprintOnce     sync.Once
	fingerprint         string
	functionIndex       map[string]Function
	factoryIndex        map[string]Factory
	methodIndex         map[string]Method
	typeIndex           map[string]Type
	fieldIndex          map[string]Field
	globalIndex         map[string]Global
	methodsByName       map[string][]Method
)

func buildCatalog(functions []Function, factories []Factory, methods []Method, types []Type, fields []Field, globals []Global) {
	thirdPartyFunctions = append([]Function(nil), functions...)
	thirdPartyFactories = append([]Factory(nil), factories...)
	thirdPartyMethods = append([]Method(nil), methods...)
	functionIndex = makeIndex(thirdPartyFunctions, thirdPartyFactories)
	factoryIndex = makeFactoryIndex(thirdPartyFactories)
	methodIndex = makeMethodIndex(thirdPartyMethods)
	typeIndex = makeTypeIndex(types)
	fieldIndex = makeFieldIndex(fields)
	globalIndex = makeGlobalIndex(globals)
	methodsByName = makeMethodsByNameIndex(methodIndex)
}

// LookupGlobal returns an exact third-party package value.
func LookupGlobal(language, packagePath, name string) (Global, bool) {
	value, ok := globalIndex[symbolKey(language, packagePath, name)]
	return value, ok
}

// LookupFieldType returns an exact third-party receiver field type.
func LookupFieldType(language, packagePath, receiverType, name string) (string, bool) {
	field, ok := fieldIndex[symbolKey(language, packagePath, receiverType, name)]
	return field.Type, ok
}

// LookupType returns an exact catalogued third-party type.
func LookupType(language, packagePath, name string) (Type, bool) {
	value, ok := typeIndex[symbolKey(language, packagePath, name)]
	return value, ok
}

// CatalogFingerprint returns the stable identity of the effective catalog.
func CatalogFingerprint() string {
	fingerprintOnce.Do(func() {
		payload, err := json.Marshal(struct {
			Functions []Function        `json:"functions"`
			Factories []Factory         `json:"factories"`
			Methods   []Method          `json:"methods"`
			Types     map[string]Type   `json:"types"`
			Fields    map[string]Field  `json:"fields"`
			Globals   map[string]Global `json:"globals"`
			Headers   []Header          `json:"headers"`
		}{thirdPartyFunctions, thirdPartyFactories, thirdPartyMethods, typeIndex, fieldIndex, globalIndex, catalogHeaders})
		if err != nil {
			fingerprint = "unavailable"
			return
		}
		fingerprint = contenthash.FullHex(payload)
	})
	return fingerprint
}

// LookupFunction returns an exact catalogued package function.
func LookupFunction(language, packagePath, name string) (Function, bool) {
	value, ok := functionIndex[symbolKey(language, packagePath, name)]
	return value, ok
}

// LookupFactoryReturn returns an exact catalogued factory.
func LookupFactoryReturn(language, packagePath, name string) (Factory, bool) {
	value, ok := factoryIndex[symbolKey(language, packagePath, name)]
	return value, ok
}

// LookupReceiverMethod returns an exact catalogued receiver method.
func LookupReceiverMethod(language, packagePath, receiverType, name string) (Method, bool) {
	value, ok := methodIndex[symbolKey(language, packagePath, receiverType, name)]
	return value, ok
}

// FindReceiverMethodCandidatesByName returns deterministic non-authoritative candidates.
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

func makeMethodsByNameIndex(methods map[string]Method) map[string][]Method {
	byName := make(map[string][]Method)
	for _, method := range methods {
		key := symbolKey(method.Language, method.Name)
		byName[key] = append(byName[key], method)
	}
	for key := range byName {
		sort.Slice(byName[key], func(i, j int) bool {
			if byName[key][i].PackagePath != byName[key][j].PackagePath {
				return byName[key][i].PackagePath < byName[key][j].PackagePath
			}
			return byName[key][i].ReceiverType < byName[key][j].ReceiverType
		})
	}
	return byName
}

// ArityCompatible reports whether two optional argument ranges intersect.
func ArityCompatible(expected, actual *basetypes.ArityRange) bool {
	if expected == nil || actual == nil {
		return true
	}
	return expected.Intersects(*actual)
}

func symbolKey(parts ...string) string {
	return strings.Join(parts, "\x00")
}

func makeIndex(values []Function, factories []Factory) map[string]Function {
	index := make(map[string]Function, len(values)+len(factories))
	for _, value := range values {
		key := symbolKey(value.Language, value.PackagePath, value.Name)
		if _, exists := index[key]; exists {
			panic("duplicate third-party function metadata")
		}
		index[key] = value
	}
	for _, value := range factories {
		key := symbolKey(value.Language, value.PackagePath, value.Name)
		if _, exists := index[key]; exists {
			panic("duplicate third-party function metadata")
		}
		index[key] = value.Function
	}
	return index
}

func makeFactoryIndex(values []Factory) map[string]Factory {
	index := make(map[string]Factory, len(values))
	for _, value := range values {
		key := symbolKey(value.Language, value.PackagePath, value.Name)
		if _, exists := index[key]; exists {
			panic("duplicate third-party factory metadata")
		}
		index[key] = value
	}
	return index
}

func makeMethodIndex(values []Method) map[string]Method {
	index := make(map[string]Method, len(values))
	for _, value := range values {
		key := symbolKey(value.Language, value.PackagePath, value.ReceiverType, value.Name)
		if _, exists := index[key]; exists {
			panic("duplicate third-party method metadata")
		}
		index[key] = value
	}
	return index
}

func makeTypeIndex(values []Type) map[string]Type {
	index := make(map[string]Type, len(values))
	for _, value := range values {
		key := symbolKey(value.Language, value.PackagePath, value.Name)
		if _, exists := index[key]; exists {
			panic("duplicate third-party type metadata")
		}
		index[key] = value
	}
	return index
}

func makeFieldIndex(values []Field) map[string]Field {
	index := make(map[string]Field, len(values))
	for _, value := range values {
		key := symbolKey(value.Language, value.PackagePath, value.ReceiverType, value.Name)
		if _, exists := index[key]; exists {
			panic("duplicate third-party field metadata")
		}
		index[key] = value
	}
	return index
}

// makeGlobalIndex builds the exact package-global lookup index.
func makeGlobalIndex(values []Global) map[string]Global {
	index := make(map[string]Global, len(values))
	for _, value := range values {
		key := symbolKey(value.Language, value.PackagePath, value.Name)
		if _, exists := index[key]; exists {
			panic("duplicate third-party global metadata")
		}
		index[key] = value
	}
	return index
}
