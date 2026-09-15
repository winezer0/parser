// Package metaconfig provides strict loading helpers for embedded langmeta YAML.
package metaconfig

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"sort"
	"strings"

	"github.com/winezer0/parser/basetypes"
	"github.com/winezer0/parser/langmeta/internal/matcher"
	"gopkg.in/yaml.v3"
)

const CurrentSchemaVersion = 1

// PackageRule is the YAML representation of a package matching rule.
type PackageRule struct {
	Pattern string `yaml:"pattern"`
	Match   string `yaml:"match"`
}

// PackageCatalog is the shared YAML shape for language package classification.
// Normalization is optional for sources such as third-party package catalogs.
type PackageCatalog struct {
	Normalization string        `yaml:"normalization,omitempty"`
	PackageRules  []PackageRule `yaml:"package_rules,omitempty"`
}

// Arity is the YAML representation of a callable arity range.
type Arity struct {
	Min int  `yaml:"min"`
	Max *int `yaml:"max,omitempty"`
}

// SymbolSpec is the shared YAML shape for built-in, standard-library, and
// external callable metadata. Package and receiver are optional for built-ins.
type SymbolSpec struct {
	Package     string   `yaml:"package,omitempty"`
	Receiver    string   `yaml:"receiver,omitempty"`
	Name        string   `yaml:"name"`
	Kind        string   `yaml:"kind"`
	ReturnType  string   `yaml:"return_type,omitempty"`
	ReturnTypes []string `yaml:"return_types,omitempty"`
	Arity       *Arity   `yaml:"arity,omitempty"`
	ParamTypes  []string `yaml:"param_types,omitempty"`
}

// SymbolCatalog is the shared YAML shape for exact symbol metadata.
type SymbolCatalog struct {
	Symbols []SymbolSpec `yaml:"symbols,omitempty"`
	Types   []TypeSpec   `yaml:"types,omitempty"`
	Fields  []FieldSpec  `yaml:"fields,omitempty"`
	Globals []GlobalSpec `yaml:"globals,omitempty"`
}

// TypeSpec is the YAML representation of an exported named type.
type TypeSpec struct {
	Package string `yaml:"package"`
	Name    string `yaml:"name"`
}

// NamedTypes validates and normalizes exported type metadata.
func (c SymbolCatalog) NamedTypes(context string) ([]TypeSpec, error) {
	result := make([]TypeSpec, 0, len(c.Types))
	seen := make(map[string]struct{}, len(c.Types))
	for _, value := range c.Types {
		value.Package = strings.TrimSpace(value.Package)
		value.Name = strings.TrimSpace(value.Name)
		if value.Package == "" || value.Name == "" {
			return nil, fmt.Errorf("%s type requires package and name", context)
		}
		key := value.Package + "\x00" + value.Name
		if _, exists := seen[key]; exists {
			return nil, fmt.Errorf("%s type %s.%s is duplicated", context, value.Package, value.Name)
		}
		seen[key] = struct{}{}
		result = append(result, value)
	}
	return result, nil
}

// CallableFallbackSpec permits low-confidence callable materialization for one exact package.
type CallableFallbackSpec struct {
	Language string `yaml:"-"`
	Package  string `yaml:"package"`
	Kind     string `yaml:"kind"`
}

// ValidateCallableFallbacks validates package-level callable fallback metadata.
func ValidateCallableFallbacks(values []CallableFallbackSpec, context string) ([]CallableFallbackSpec, error) {
	result := make([]CallableFallbackSpec, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value.Package = strings.TrimSpace(value.Package)
		value.Kind = strings.TrimSpace(value.Kind)
		if value.Package == "" {
			return nil, fmt.Errorf("%s callable fallback requires package", context)
		}
		if value.Kind != string(CallableFunction) && value.Kind != string(CallableMethod) {
			return nil, fmt.Errorf("%s callable fallback %s has unsupported kind %q", context, value.Package, value.Kind)
		}
		key := value.Package + "\x00" + value.Kind
		if _, exists := seen[key]; exists {
			return nil, fmt.Errorf("%s callable fallback %s.%s is duplicated", context, value.Package, value.Kind)
		}
		seen[key] = struct{}{}
		result = append(result, value)
	}
	return result, nil
}

// GlobalSpec is the shared YAML shape for a platform symbol with an optional qualifier.
type GlobalSpec struct {
	Package     string `yaml:"package,omitempty"`
	Qualifier   string `yaml:"qualifier,omitempty"`
	Name        string `yaml:"name"`
	Kind        string `yaml:"kind"`
	Visibility  string `yaml:"visibility"`
	Environment string `yaml:"environment,omitempty"`
}

// FieldSpec is the shared YAML shape for a typed receiver field.
type FieldSpec struct {
	Package  string `yaml:"package,omitempty"`
	Receiver string `yaml:"receiver,omitempty"`
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`
}

// CallableKind identifies the normalized kind of a callable specification.
type CallableKind string

const (
	CallableFunction CallableKind = "function"
	CallableFactory  CallableKind = "factory"
	CallableMethod   CallableKind = "method"
)

// CallableSpec is the normalized representation consumed by runtime indexes.
type CallableSpec struct {
	Language    string
	Kind        CallableKind
	Package     string
	Name        string
	Receiver    string
	ReturnType  string
	ReturnTypes []string
	Arity       *basetypes.ArityRange
	ParamTypes  []string
}

// Callables validates and normalizes the callable entries in a symbol catalog.
func (c SymbolCatalog) Callables(context string) ([]CallableSpec, error) {
	result := make([]CallableSpec, 0, len(c.Symbols))
	seen := make(map[string]struct{}, len(c.Symbols))
	for _, value := range c.Symbols {
		value.Package = strings.TrimSpace(value.Package)
		value.Receiver = strings.TrimSpace(value.Receiver)
		value.Name = strings.TrimSpace(value.Name)
		value.Kind = strings.TrimSpace(value.Kind)
		value.ReturnType = strings.TrimSpace(value.ReturnType)
		for index := range value.ReturnTypes {
			value.ReturnTypes[index] = strings.TrimSpace(value.ReturnTypes[index])
		}
		key := strings.Join([]string{value.Package, value.Receiver, value.Name}, "\x00")
		if _, exists := seen[key]; exists {
			return nil, fmt.Errorf("%s symbol %s.%s is duplicated", context, value.Package, value.Name)
		}
		arity, err := ConvertArity(value.Arity)
		if err != nil {
			return nil, fmt.Errorf("%s symbol %s.%s: %w", context, value.Package, value.Name, err)
		}
		switch CallableKind(value.Kind) {
		case CallableFunction:
			if value.Package == "" || value.Name == "" {
				return nil, fmt.Errorf("%s function requires package and name", context)
			}
			seen[key] = struct{}{}
			result = append(result, CallableSpec{Kind: CallableFunction, Package: value.Package, Name: value.Name, ReturnTypes: append([]string(nil), value.ReturnTypes...), Arity: arity})
		case CallableFactory:
			if value.Package == "" || value.Name == "" || value.ReturnType == "" && len(value.ReturnTypes) == 0 {
				return nil, fmt.Errorf("%s factory requires package, name, and return_type", context)
			}
			seen[key] = struct{}{}
			result = append(result, CallableSpec{Kind: CallableFactory, Package: value.Package, Name: value.Name, ReturnType: value.ReturnType, ReturnTypes: append([]string(nil), value.ReturnTypes...), Arity: arity})
		case CallableMethod:
			if value.Package == "" || value.Receiver == "" || value.Name == "" {
				return nil, fmt.Errorf("%s method requires package, receiver, and name", context)
			}
			seen[key] = struct{}{}
			result = append(result, CallableSpec{Kind: CallableMethod, Package: value.Package, Name: value.Name, Receiver: value.Receiver, ReturnType: value.ReturnType, ReturnTypes: append([]string(nil), value.ReturnTypes...), Arity: arity, ParamTypes: append([]string(nil), value.ParamTypes...)})
		default:
			return nil, fmt.Errorf("%s symbol %s.%s has unsupported callable kind %q", context, value.Package, value.Name, value.Kind)
		}
	}
	return result, nil
}

// Fields validates and normalizes typed receiver field metadata.
func (c SymbolCatalog) TypedFields(context string) ([]FieldSpec, error) {
	result := make([]FieldSpec, 0, len(c.Fields))
	seen := make(map[string]struct{}, len(c.Fields))
	for _, value := range c.Fields {
		value.Package = strings.TrimSpace(value.Package)
		value.Receiver = strings.TrimSpace(value.Receiver)
		value.Name = strings.TrimSpace(value.Name)
		value.Type = strings.TrimSpace(value.Type)
		if value.Package == "" || value.Receiver == "" || value.Name == "" || value.Type == "" {
			return nil, fmt.Errorf("%s field requires package, receiver, name, and type", context)
		}
		key := strings.Join([]string{value.Package, value.Receiver, value.Name}, "\x00")
		if _, exists := seen[key]; exists {
			return nil, fmt.Errorf("%s field %s.%s is duplicated", context, value.Receiver, value.Name)
		}
		seen[key] = struct{}{}
		result = append(result, value)
	}
	return result, nil
}

// GlobalSymbols validates and normalizes platform symbols.
func (c SymbolCatalog) GlobalSymbols(context string) ([]GlobalSpec, error) {
	result := make([]GlobalSpec, 0, len(c.Globals))
	seen := make(map[string]struct{}, len(c.Globals))
	for _, value := range c.Globals {
		value.Package = strings.TrimSpace(value.Package)
		value.Qualifier = strings.TrimSpace(value.Qualifier)
		value.Name = strings.TrimSpace(value.Name)
		value.Kind = strings.TrimSpace(value.Kind)
		value.Visibility = strings.TrimSpace(value.Visibility)
		value.Environment = strings.TrimSpace(value.Environment)
		kind := basetypes.NodeKind(value.Kind)
		if value.Name == "" || !basetypes.ValidNodeKind(kind) {
			return nil, fmt.Errorf("%s global %q has invalid kind %q", context, value.Name, value.Kind)
		}
		if value.Qualifier != "" && value.Package == "" {
			return nil, fmt.Errorf("%s qualified global %s requires package identity", context, value.Name)
		}
		switch value.Visibility {
		case "global", "prelude", "imported", "qualified", "runtime":
		default:
			return nil, fmt.Errorf("%s global %s has invalid visibility %q", context, value.Name, value.Visibility)
		}
		if value.Visibility == "qualified" && value.Qualifier == "" {
			return nil, fmt.Errorf("%s qualified global %s requires qualifier", context, value.Name)
		}
		if value.Visibility == "runtime" && value.Environment == "" {
			return nil, fmt.Errorf("%s runtime global %s requires environment", context, value.Name)
		}
		if value.Visibility == "runtime" && value.Environment != "browser" && value.Environment != "node" {
			return nil, fmt.Errorf("%s runtime global %s has invalid environment %q", context, value.Name, value.Environment)
		}
		if value.Visibility != "runtime" && value.Environment != "" {
			return nil, fmt.Errorf("%s non-runtime global %s must not declare environment", context, value.Name)
		}
		key := strings.Join([]string{value.Qualifier, value.Name, value.Kind}, "\x00")
		if _, exists := seen[key]; exists {
			return nil, fmt.Errorf("%s global %s.%s with kind %s is duplicated", context, value.Package, value.Name, value.Kind)
		}
		seen[key] = struct{}{}
		result = append(result, value)
	}
	return result, nil
}

// LoadFS loads sorted files matching pattern and decodes each one strictly.
func LoadFS(files fs.FS, pattern string, decode func(name string, data []byte) error) error {
	names, err := fs.Glob(files, pattern)
	if err != nil {
		return fmt.Errorf("glob %q: %w", pattern, err)
	}
	sort.Strings(names)
	for _, name := range names {
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		if err := decode(name, data); err != nil {
			return fmt.Errorf("decode %s: %w", name, err)
		}
	}
	return nil
}

// LoadFile reads and strictly decodes one embedded YAML file.
func LoadFile(files fs.FS, name string, target any) error {
	data, err := fs.ReadFile(files, name)
	if err != nil {
		return fmt.Errorf("read %s: %w", name, err)
	}
	return DecodeStrict(data, name, target)
}

// DecodeStrict decodes one YAML document and rejects unknown fields.
func DecodeStrict(data []byte, name string, target any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("%s: multiple YAML documents are not supported", name)
		}
		return fmt.Errorf("%s: invalid trailing YAML: %w", name, err)
	}
	return nil
}

// ValidateSchema checks the only supported schema version.
func ValidateSchema(version int) error {
	if version != CurrentSchemaVersion {
		return fmt.Errorf("unsupported schema_version %d, want %d", version, CurrentSchemaVersion)
	}
	return nil
}

// CompilePackageRules validates and converts package rules shared by stdlib
// and thirdparty configuration sources.
func CompilePackageRules(values []PackageRule, context string) ([]matcher.PackageRule, error) {
	rules := make([]matcher.PackageRule, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		pattern := strings.TrimSpace(value.Pattern)
		mode := matcher.Mode(strings.TrimSpace(value.Match))
		if pattern == "" || (mode != matcher.Exact && mode != matcher.Prefix && mode != matcher.Root) {
			return nil, fmt.Errorf("%s package rule has invalid pattern %q or match %q", context, value.Pattern, value.Match)
		}
		key := string(mode) + "\x00" + pattern
		if _, exists := seen[key]; exists {
			return nil, fmt.Errorf("%s package rule %q with match %q is duplicated", context, pattern, value.Match)
		}
		seen[key] = struct{}{}
		rules = append(rules, matcher.PackageRule{Pattern: pattern, Mode: mode})
	}
	return rules, nil
}

// ParseNormalization validates and defaults a package-path normalization mode.
func ParseNormalization(value, context string) (matcher.Normalization, error) {
	normalization := matcher.Normalization(strings.TrimSpace(value))
	if normalization == "" {
		return matcher.NormalizeIdentity, nil
	}
	switch normalization {
	case matcher.NormalizeIdentity, matcher.NormalizeTopLevel, matcher.NormalizeRustRoot, matcher.NormalizeNodeCore:
		return normalization, nil
	default:
		return "", fmt.Errorf("%s: invalid normalization %q", context, value)
	}
}

// ConvertArity converts a YAML arity range into the parser representation.
func ConvertArity(value *Arity) (*basetypes.ArityRange, error) {
	if value == nil {
		return nil, nil
	}
	rangeValue, err := basetypes.NewArityRange(value.Min, value.Max)
	if err != nil {
		return nil, err
	}
	return &rangeValue, nil
}
